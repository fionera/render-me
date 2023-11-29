package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"path/filepath"
	"strings"
	"sync"

	"github.com/mewspring/blend"
	"github.com/mewspring/blend/block"
	v305 "github.com/mewspring/blend/block/v305"
	v400 "github.com/mewspring/blend/block/v400"
	v401 "github.com/mewspring/blend/block/v401"
	"github.com/mewspring/blend/file"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"

	"github.com/fionera/render-me/pkgs/creds"
)

var force bool

type transportFunc func(*http.Request) (*http.Response, error)

func (t transportFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return t(request)
}

func foobar(request *http.Request) (*http.Response, error) {
	log.Printf("doing request: %s - %s", request.URL.String(), request.Header)
	return http.DefaultTransport.RoundTrip(request)
}

func main() {
	flag.BoolVar(&force, "force", false, "")
	flag.Parse()

	log.SetFlags(log.LstdFlags | log.Lshortfile)
	client, err := minio.New(creds.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(creds.AccessKeyID, creds.SecretAccessKey, ""),
		Secure: creds.UseSSL,
		//		Transport: transportFunc(foobar),
	})
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()

	var wg sync.WaitGroup

	var initWG sync.WaitGroup
	initWG.Add(1)
	go initialRunner(client, ctx, &wg, &initWG)

	initWG.Wait()
	wg.Wait()
	log.Println("bye bye")
}

func listener(client *minio.Client, ctx context.Context, bucket string, wg *sync.WaitGroup, wait *sync.WaitGroup) {
	defer wg.Done()

	notification := client.ListenBucketNotification(ctx, bucket, "", ".blend", []string{
		"s3:ObjectCreated:*",
	})

	wait.Wait()
	for info := range notification {
		if info.Err != nil {
			log.Println(info.Err)
			continue
		}

		for _, record := range info.Records {
			if err := handleObject(client, ctx, bucket, record.S3.Object.Key); err != nil {
				log.Println(err)
			}
		}
	}
}

func initialRunner(client *minio.Client, ctx context.Context, wg *sync.WaitGroup, initWG *sync.WaitGroup) {
	buckets, err := client.ListBuckets(ctx)
	if err != nil {
		log.Println(err)
	}
	log.Printf("Found %d buckets", len(buckets))

	for _, bucket := range buckets {
		log.Println("Working on bucket:", bucket.Name)
		wg.Add(1)
		go listener(client, ctx, bucket.Name, wg, initWG)

		objects := client.ListObjects(ctx, bucket.Name, minio.ListObjectsOptions{})

		for object := range objects {
			if err := handleObject(client, ctx, bucket.Name, object.Key); err != nil {
				log.Println(err)
			}
		}
	}
	log.Println("Initial runner complete")
	initWG.Done()
}

type objectInfo struct {
	name          string
	start         int
	end           int
	missingImages []string
}

func (o objectInfo) String() string {
	return fmt.Sprintf("Start: %d; End: %d; Missing Images: %s", o.start, o.end, strings.Join(o.missingImages, "; "))
}

func handleObject(client *minio.Client, ctx context.Context, bucket, key string) error {
	if !strings.HasSuffix(key, ".blend") {
		return nil
	}

	currentTags, err := client.GetObjectTagging(ctx, bucket, key, minio.GetObjectTaggingOptions{})
	if err != nil {
		return err
	}

	const framesTag = "frames"
	const missingImagesTag = "missingImages"
	const packedTag = "packed"

	_, okFrames := currentTags.ToMap()[framesTag]
	_, okPacked := currentTags.ToMap()[packedTag]
	if okFrames && okPacked && !force {
		log.Printf("Skipping %s", key)
		return nil
	}

	log.Printf("Fetching %s/%s", bucket, key)
	objInfo, err := readObject(client, ctx, bucket, key)
	if err != nil {
		return err
	}

	log.Println(objInfo)
	if err := currentTags.Set(framesTag, fmt.Sprintf("%d..%d", objInfo.start, objInfo.end)); err != nil {
		return err
	}

	missingImagesTagValue := strings.Join(objInfo.missingImages, " /_/ ")
	if missingImagesTagValue == "" {
		missingImagesTagValue = "none"
	}
	missingImagesTagValue = missingImagesTagValue[:min(len(missingImagesTagValue), 255)]
	if err := currentTags.Set(missingImagesTag, missingImagesTagValue); err != nil {
		err = fmt.Errorf("with value %q: %v", missingImagesTagValue, err)
		log.Println(err)
		currentTags.Set(missingImagesTag, "check logs")
	}

	if err := currentTags.Set(packedTag, fmt.Sprintf("%t", len(objInfo.missingImages) == 0)); err != nil {
		return err
	}

	if err := client.PutObjectTagging(ctx, bucket, key, currentTags, minio.PutObjectTaggingOptions{}); err != nil {
		return err
	}

	return nil
}

type countedReader struct {
	r   io.Reader
	pos int64
}

func (c *countedReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.pos += int64(n)
	return n, err
}

func readObject(client *minio.Client, ctx context.Context, bucket, key string) (objectInfo, error) {
	var objInfo objectInfo

	object, err := client.GetObject(ctx, bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return objInfo, err
	}

	objInfo.name = key

	var buf bytes.Buffer
	if _, err := io.Copy(&buf, object); err != nil {
		return objectInfo{}, err
	}

	reader, err := file.NewReader(bytes.NewReader(buf.Bytes()))
	if err != nil {
		return objectInfo{}, err
	}

	b, err := blend.Decode(reader)
	if err != nil {
		return objectInfo{}, err
	}

	dna, err := b.GetDNA()
	if err != nil {
		return objInfo, fmt.Errorf("fetching dna: %v", err)
	}

	var missingFiles []string
	for _, blk := range b.Blocks {
		switch blk.Hdr.Code {
		case block.CodeSC, block.CodeIM:
		default:
			continue
		}

		if err = blk.ParseBody(dna); err != nil {
			return objInfo, fmt.Errorf("parsing block body: %v", err)
		}

		switch body := blk.Body.(type) {
		case *v305.Scene:
			objInfo.start = int(body.R.Sfra)
			objInfo.end = int(body.R.Efra)
		case *v400.Scene:
			objInfo.start = int(body.R.Sfra)
			objInfo.end = int(body.R.Efra)
		case *v401.Scene:
			objInfo.start = int(body.R.Sfra)
			objInfo.end = int(body.R.Efra)
		case *v305.Image:
			if body.Packedfile.Valid() {
				continue
			}
			name := int8SliceToString(body.Name)
			if len(name) == 0 {
				continue
			}
			missingFiles = append(missingFiles, name)

			name = strings.ReplaceAll(name, string('\\'), "/")
			name = strings.ReplaceAll(name, "#", "")
			name = strings.ReplaceAll(name, ";", "")
			name = filepath.ToSlash(name)
			_, name = filepath.Split(name)
			objInfo.missingImages = append(objInfo.missingImages, name)
		case *v400.Image:
			if body.Packedfile.Valid() {
				continue
			}
			name := int8SliceToString(body.Name)
			if len(name) == 0 {
				continue
			}
			missingFiles = append(missingFiles, name)

			name = strings.ReplaceAll(name, string('\\'), "/")
			name = strings.ReplaceAll(name, "#", "")
			name = strings.ReplaceAll(name, ";", "")
			name = filepath.ToSlash(name)
			_, name = filepath.Split(name)
			objInfo.missingImages = append(objInfo.missingImages, name)
		case *v401.Image:
			if body.Packedfile.Valid() {
				continue
			}
			name := int8SliceToString(body.Name)
			if len(name) == 0 {
				continue
			}
			missingFiles = append(missingFiles, name)

			name = strings.ReplaceAll(name, string('\\'), "/")
			name = strings.ReplaceAll(name, "#", "")
			name = strings.ReplaceAll(name, ";", "")
			name = filepath.ToSlash(name)
			_, name = filepath.Split(name)
			objInfo.missingImages = append(objInfo.missingImages, name)
		}
	}

	fmt.Printf("File: %s\n%s\n\n", key, strings.Join(missingFiles, "\n"))

	return objInfo, nil
}

func int8SliceToString(s [1024]uint8) string {
	var sb strings.Builder
	for _, v := range s {
		if v != 0 {
			sb.WriteByte(byte(v))
		}
	}
	return sb.String()
}
