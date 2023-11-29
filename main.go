package main

import (
	"log"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	_ "github.com/rclone/rclone/backend/local"
	_ "github.com/rclone/rclone/backend/s3"
	"github.com/rclone/rclone/cmd"
	_ "github.com/rclone/rclone/cmd/copy"
	_ "github.com/rclone/rclone/cmd/copyto"
	_ "github.com/rclone/rclone/cmd/watch"

	"github.com/fionera/render-me/pkgs/creds"
)

func main() {
	if len(os.Args) >= 2 {
		switch os.Args[1] {
		case "rclone":
			os.Args = os.Args[1:]
			cmd.Main()
			return
		default:
		}
	}

	client, err := minio.New(creds.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(creds.AccessKeyID, creds.SecretAccessKey, ""),
		Secure: creds.UseSSL,
	})
	if err != nil {
		log.Fatal(err)
	}

	bucketName := creds.BucketName
	if len(os.Args) >= 2 {
		bucketName = os.Args[1]
	}

	p := tea.NewProgram(newProjectModel(client, bucketName), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		log.Fatalf("Alas, there's been an error: %v", err)
	}
}

const (
	sessionName = "render"
)
