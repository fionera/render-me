package storage

import (
	"context"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

func NewClient(endpoint, accessKey, secretKey, bucket string) (*Client, error) {
	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: true,
	})
	if err != nil {
		return nil, err
	}

	return &Client{client, bucket}, nil
}

type Client struct {
	c      *minio.Client
	bucket string
}

func (sc *Client) FetchProjectList(ctx context.Context) *ProjectList {
	objects := sc.c.ListObjects(ctx, sc.bucket, minio.ListObjectsOptions{
		WithMetadata: true,
		Recursive:    true,
	})

	pl := &ProjectList{
		projects: make(map[string]*projectInfo),
	}

	for object := range objects {
		pl.addObject(object)
	}

	return pl
}