package main

import (
	"log"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/fionera/render-me/internal/storage"
)

const (
	endpoint        = ""
	accessKeyID     = ""
	secretAccessKey = ""
	bucketName      = ""
	sessionName     = "render"
)

func main() {
	// fix for colors inside tmux
	os.Setenv("COLORTERM", "truecolor")

	storageClient, err := storage.NewClient(endpoint, accessKeyID, secretAccessKey, bucketName)
	if err != nil {
		log.Fatal(err)
	}

	m := newProjectModel(storageClient)
	p := tea.NewProgram(m, tea.WithAltScreen(), tea.WithFilter(m.filter))
	if _, err := p.Run(); err != nil {
		log.Fatalf("Alas, there's been an error: %v", err)
	}
}
