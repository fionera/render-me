package main

import (
	"context"
	"log"

	"github.com/fionera/render-me/internal/storage"
)

const (
	endpoint        = ""
	accessKeyID     = ""
	secretAccessKey = ""
	bucketName      = ""
)

func main() {
	storageClient, err := storage.NewClient(endpoint, accessKeyID, secretAccessKey, bucketName)
	if err != nil {
		log.Fatal(err)
	}

	list := storageClient.FetchProjectList(context.Background())
	m := list.MissingFrames()
	for name, ints := range m {
		log.Println(name, ints)
	}
}
