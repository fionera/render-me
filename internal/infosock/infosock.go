package infosock

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"path/filepath"
	"strings"
)

type Event struct {
	Action        string `json:"action"`
	FrameCurrent  int    `json:"frame_current"`
	FrameStart    int    `json:"frame_start"`
	FrameEnd      int    `json:"frame_end"`
	Filepath      string `json:"filepath"`
	FileExtension string `json:"file_extension"`
	BlendFilePath string `json:"blend_filepath"`
}

const (
	RenderPost = "render_post"
	RenderInit = "render_init"
	RenderWrite = "render_write"
	RenderCancel = "render_cancel"
	RenderComplete = "render_complete"
)

func (e Event) FramePath() string {
	// find the base path before the placeholder
	s := e.Filepath[:strings.Index(e.Filepath, "#")]

	// append the filename
	s += e.FrameFileName()

	// replace // with the blend file dir
	s = strings.Replace(s, "//", filepath.Dir(e.BlendFilePath)+"/", 1)
	return s
}

func (e Event) FrameFileName() string {
	return fmt.Sprintf("%0*d%s", strings.Count(e.Filepath, "#"), e.FrameCurrent, e.FileExtension)
}

func (e Event) BlendFileName() string {
	return filepath.Base(e.BlendFilePath)
}

func (e Event) ProjectName() string {
	fileName := e.BlendFileName()
	extLen := len(filepath.Ext(e.BlendFileName()))
	return fileName[:len(fileName)-extLen]
}

func (e Event) FrameCount() int {
	return 1 + e.FrameEnd - e.FrameStart
}

func newConnHandler(conn net.Conn, c chan<- Event) {
	s := bufio.NewScanner(conn)
	for s.Scan() {
		var e Event
		dec := json.NewDecoder(bytes.NewReader(s.Bytes()))
		dec.DisallowUnknownFields()

		if err := dec.Decode(&e); err != nil {
			log.Printf("failed decoding event: %v", err)
			continue
		}
		c <- e
	}
}

func New(l net.Listener) <-chan Event {
	c := make(chan Event)
	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				log.Printf("failed accepting connection: %v", err)
				if errors.Is(err, net.ErrClosed) {
					break
				}
				continue
			}

			go newConnHandler(conn, c)
		}

		close(c)
	}()

	return c
}
