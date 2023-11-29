package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"connectrpc.com/connect"

	render_mev1 "github.com/fionera/render-me/gen/proto/render_me/v1"
	"github.com/fionera/render-me/gen/proto/render_me/v1/render_mev1connect"
)

const (
	endpoint        = ""
	accessKeyID     = ""
	secretAccessKey = ""
	useSSL          = true
	bucketName      = "flamenco"
)

func main() {
	hostname, err := os.Hostname()
	if err != nil {
		log.Fatal(err)
	}

	client := render_mev1connect.NewCallbackServiceClient(http.DefaultClient, "http://127.0.0.1:8123")
	go func() {
		for {
			_, err := client.Heartbeat(context.Background(), connect.NewRequest(&render_mev1.HeartbeatRequest{
				MachineId: hostname,
			}))
			if err != nil {
				log.Fatal(err)
			}

			time.Sleep(1 * time.Second)
		}
	}()

	select {}
	//client, err := minio.New(endpoint, &minio.Options{
	//	Creds:  credentials.NewStaticV4(accessKeyID, secretAccessKey, ""),
	//	Secure: useSSL,
	//})
	//if err != nil {
	//	log.Fatal(err)
	//}
	//
	//listen, err := net.Listen("unix", "/tmp/info.sock")
	//if err != nil {
	//	log.Fatal(err)
	//}
	//
	//events := infosock.New(listen)
	//for event := range events {
	//	log.Println(event)
	//}

}
