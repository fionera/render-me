package main

import (
	"context"
	"log"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"sync"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/vbauerster/mpb/v8"
	"github.com/vbauerster/mpb/v8/decor"

	"github.com/fionera/render-me/internal/blender"
	"github.com/fionera/render-me/internal/infosock"
)

func setupInfoSock(ctx context.Context, addr string) (<-chan infosock.Event, error) {
	var lc net.ListenConfig
	_ = os.Remove(addr) // remove if exists
	listen, err := lc.Listen(ctx, "unix", addr)
	if err != nil {
		return nil, err
	}

	return infosock.New(listen), nil
}

const fileName = ""

const (
	sessionName     = "render"
	endpoint        = ""
	accessKeyID     = ""
	secretAccessKey = ""
	useSSL          = true
	bucketName      = ""
)

func main() {
	var wg sync.WaitGroup
	p := mpb.New(
		mpb.WithWidth(64),
		mpb.WithWaitGroup(&wg),
	)
	log.SetOutput(p)

	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, os.Interrupt)

	ctx, cancelFunc := context.WithCancel(context.Background())
	go func() {
		<-signalChan
		log.Println("Cancel requested!")
		cancelFunc()
		<-signalChan
		log.Println("cancel again for exit(1)")
		<-signalChan
		log.Fatal("force exit requested!")
	}()

	log.Println("Creating info sock")
	events, err := setupInfoSock(ctx, "/tmp/info.sock")
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Creating minio client")
	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKeyID, secretAccessKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		log.Fatal(err)
	}

	var (
		projectMap    = make(map[string]*mpb.Bar)
		projectMapMtx sync.Mutex
	)

	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case event, ok := <-events:
				if !ok {
					cancelFunc()
					return
				}

				log.Printf("%+v", event)
				switch event.Action {
				case "render_post":
					projectMapMtx.Lock()
					bar := projectMap[event.ProjectName()]
					projectMapMtx.Unlock()

					if bar == nil {
						continue
					}

					bar.Increment()

					log.Printf("%+v", event)

				case "render_init":
					projectMapMtx.Lock()
					bar := projectMap[event.ProjectName()]
					projectMapMtx.Unlock()

					if bar == nil {
						bar = p.AddBar(
							int64(event.FrameCount()),
							mpb.PrependDecorators(
								decor.Name(event.ProjectName()),
								decor.CountersNoUnit("%d / %d", decor.WCSyncSpace),
							),
							mpb.AppendDecorators(
								decor.Percentage(decor.WCSyncSpace),
								decor.OnComplete(decor.AverageETA(decor.ET_STYLE_GO), "done"),
							),
						)

						projectMapMtx.Lock()
						projectMap[event.ProjectName()] = bar
						projectMapMtx.Unlock()
					}

					log.Printf("%+v", event)

				case "render_write":
					srcPath := event.FramePath()

					dstPath := filepath.Join(event.ProjectName(), event.FrameFileName())

					wg.Add(1)
					go func() {
						defer wg.Done()

						log.Printf("Uploading File: %s -> %s", srcPath, dstPath)

						f, err := os.Open(srcPath)
						if err != nil {
							log.Println(err)
							return
						}

						stat, err := f.Stat()
						if err != nil {
							log.Println(err)
							return
						}

						b := p.AddBar(stat.Size(),
							mpb.PrependDecorators(
								decor.Counters(decor.SizeB1024(0), "% .2f / % .2f"),
							),
							mpb.AppendDecorators(
								decor.EwmaETA(decor.ET_STYLE_GO, 30),
								decor.Name(" ] "),
								decor.EwmaSpeed(decor.SizeB1024(0), "% .2f", 60),
							),
							mpb.BarRemoveOnComplete(),
						)

						r := b.ProxyReader(f)
						_, err = client.PutObject(ctx, bucketName, dstPath, r, stat.Size(), minio.PutObjectOptions{})
						if err != nil {
							b.Abort(true)
							log.Println(err)
							return
						}
						r.Close()
						f.Close()

						if err := os.Remove(srcPath); err != nil {
							log.Println(err)
						}
						log.Printf("Deleted file: %s", srcPath)
					}()

				case "render_cancel":
					projectMapMtx.Lock()
					bar := projectMap[event.ProjectName()]
					bar.Abort(false)
					delete(projectMap, event.ProjectName())
					projectMapMtx.Unlock()

				case "render_complete":
					projectMapMtx.Lock()
					bar := projectMap[event.ProjectName()]
					bar.Abort(true)
					delete(projectMap, event.ProjectName())
					projectMapMtx.Unlock()

					//log.Println("Render complete. Exiting infosock loop.")
					//return
				}
			case <-ctx.Done():
				cancelFunc()
				return
			}
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()

		args := blender.Args{
			PythonExpression: blender.InfoAndCleanupScript,
			Format:           "PNG",
			Range:            "1..10",
			RenderOutput:     "//######",
		}

		log.Printf("Starting blender with args: %s", args.ToArguments(fileName))
		cmd := exec.CommandContext(ctx, "blender", args.ToArguments(fileName)...)

		cmd.Stdin = nil
		cmd.Stderr = p
		cmd.Stdout = p
		if err := cmd.Run(); err != nil {
			log.Println(err)
		}
	}()

	p.Wait()
}
