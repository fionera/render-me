package storage

import (
	"cmp"
	"fmt"
	"log"
	"math"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/table"
	"github.com/dustin/go-humanize"
	"github.com/minio/minio-go/v7"
)

type ProjectList struct {
	projects    map[string]*projectInfo
	errors      []string
	TotalFrames int
	DoneFrames  int
}

func (pl *ProjectList) project(s string) *projectInfo {
	if _, ok := pl.projects[s]; !ok {
		pl.projects[s] = new(projectInfo)
	}
	return pl.projects[s]
}

type projectInfo struct {
	blendSize  uint64
	frameInfos struct {
		count int
		size  uint64
	}
	frameRangeString string
	frameRange       struct {
		start int
		end   int
	}
	foundFrames   []int
	parseErr      error
	missingImages string
}

func filename(s string) string {
	ext := filepath.Ext(s)
	return s[:len(s)-len(ext)]
}

func (p *projectInfo) FramesSize() string {
	return humanize.Bytes(p.frameInfos.size)
}

func (p *projectInfo) FileSize() string {
	return humanize.Bytes(p.blendSize)
}

func (p *projectInfo) FramesCount() int {
	return p.frameRange.end - (p.frameRange.start - 1)
}

func (p *projectInfo) FramesRange() string {
	if !p.IsValid() {
		return "???? - ????"
	}
	return fmt.Sprintf("%0.4d..%0.4d", p.frameRange.start, p.frameRange.end)
}

func (p *projectInfo) PercentageDone() string {
	if p.FramesCount() < p.frameInfos.count {
		return "n/a"
	}

	percent := 0
	if p.IsValid() {
		percent = int(math.Floor(float64(p.frameInfos.count) / float64(p.FramesCount()) * 100))
	}

	return fmt.Sprintf("%0.3d%%", percent)
}

func (p *projectInfo) MissingFrames() string {
	if !p.IsValid() {
		return "????"
	}
	return fmt.Sprintf("%d", p.FramesCount()-p.frameInfos.count)
}
func (p *projectInfo) Completion() string {
	if !p.IsValid() {
		return "????/???? - ???%"
	}
	return fmt.Sprintf("%0.4d/%0.4d - %s", p.frameInfos.count, p.FramesCount(), p.PercentageDone())
}

func (p *projectInfo) IsValid() bool {
	return p.parseErr == nil
}

func (p *projectInfo) parse() error {
	_, p.parseErr = fmt.Sscanf(p.frameRangeString, "%d..%d", &p.frameRange.start, &p.frameRange.end)
	return p.parseErr
}

func (p *projectInfo) Packed() string {
	return p.missingImages
}

func readFrameRangeTag(tags minio.URLMap) string {
	for k, v := range tags {
		if strings.HasPrefix(k, "frame") {
			return v
		}
	}
	return ""
}

func readMissingImages(tags minio.URLMap) string {
	for k, v := range tags {
		if strings.HasPrefix(k, "packed") {
			return v
		}
	}
	return "????"
}

func (pl *ProjectList) MissingFrames() map[string][]int {
	m := make(map[string][]int)
	for name, info := range pl.projects {
		if len(info.foundFrames) == 0 {
			log.Println("No frames found:", name)
			continue
		}

		slices.Sort(info.foundFrames)

		var missingFrames []int
		lastFrame := info.foundFrames[0]
		for _, frame := range info.foundFrames[1:] {
			if lastFrame+1 != frame {
				missingFrames = append(missingFrames, lastFrame+1)
			}
			lastFrame = frame
		}

		if len(missingFrames) == 0 {
			log.Println("No missing frames found:", name)
			continue
		}

		m[name] = missingFrames
	}

	return m
}

func (pl *ProjectList) addObject(object minio.ObjectInfo) {
	dir, file := filepath.Split(object.Key)
	dir = strings.TrimSuffix(dir, "/")

	// A non-empty dir means we are working with the project output.
	if dir != "" {
		p := pl.project(dir)

		if atoi, err := strconv.Atoi(filename(file)); err == nil {
			p.foundFrames = append(p.foundFrames, atoi)
		}
		pl.DoneFrames++
		p.frameInfos.count++
		p.frameInfos.size += uint64(object.Size)
		return
	}

	p := pl.project(filename(file))
	p.blendSize = uint64(object.Size)

	p.frameRangeString = readFrameRangeTag(object.UserTags)
	p.missingImages = readMissingImages(object.UserTags)

	if err := p.parse(); err != nil {
		pl.errors = append(pl.errors, fmt.Sprintf("failed parsing project file: %s - %v", file, err))
	}
	pl.TotalFrames += p.FramesCount()
}

func (pl *ProjectList) Errors() []string {
	return pl.errors
}

func (pl *ProjectList) Data(filterComplete bool) (columns []table.Column, rows []table.Row) {
	columns = []table.Column{
		{Title: "Name"},
		{Title: "Filesize"},
		{Title: "Range"},
		{Title: "Completion"},
		{Title: "Missing Frames"},
		{Title: "Frames size"},
		{Title: "Packed"},
	}

	for i := range columns {
		columns[i].Width = len(columns[i].Title)
	}

	const rowIndexName = 0
	for name, pi := range pl.projects {
		row := table.Row{
			name,
			pi.FileSize(),
			pi.FramesRange(),
			pi.Completion(),
			pi.MissingFrames(),
			pi.FramesSize(),
			pi.Packed(),
		}

		if filterComplete && pi.MissingFrames() == "0" {
			continue
		}

		for i, s := range row {
			// dynamically set the row width to the fitting value
			columns[i].Width = max(columns[i].Width, len(s))
		}

		rows = append(rows, row)
	}

	slices.SortFunc(rows, func(a, b table.Row) int {
		return cmp.Compare(a[rowIndexName], b[rowIndexName])
	})

	return
}
