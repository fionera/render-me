package main

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/dustin/go-humanize"
	gotmux "github.com/jubnzv/go-tmux"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/notification"
)

type projectModel struct {
	table         table.Model
	client        *minio.Client
	errors        []string
	spinner       spinner.Model
	projectList   *projectList
	filtered      bool
	windowSize    tea.WindowSizeMsg
	progressTable table.Model
	renderError   renderFinishedMsg
	server        *gotmux.Server
	bucketName    string
}

func (m projectModel) height() int {
	height := m.windowSize.Height
	height -= 5 // progress table
	height -= 5 // table borders + header
	height -= len(m.errors)
	if m.renderError.error != nil {
		height--
	}
	return height
}

func (m projectModel) attachTmuxIfExists() tea.Cmd {
	hasSession, err := m.server.HasSession(sessionName)
	if err != nil {
		return nil
	}

	if !hasSession {
		return nil
	}

	var args []string
	// If run inside tmux, switch the current session to the new one.
	if !gotmux.IsInsideTmux() {
		args = append(args, "attach-session", "-t", sessionName)
	} else {
		args = append(args, "switch-client", "-t", sessionName)
	}

	return tea.ExecProcess(exec.Command("tmux", args...), func(err error) tea.Msg {
		return renderFinishedMsg{err}
	})
}

func (m projectModel) Init() tea.Cmd {
	return tea.Batch(
		m.attachTmuxIfExists(),
		func() tea.Msg {
			return fetchProjectList(m.client, m.bucketName)
		},
		m.spinner.Tick,
	)
}

type renderFinishedMsg struct {
	error
}

func (m projectModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	m.table, cmd = m.table.Update(msg)

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "r":
			m.projectList = nil
			return m, func() tea.Msg {
				return fetchProjectList(m.client, m.bucketName)
			}
		case "f":
			if m.projectList == nil {
				return m, nil
			}

			m.filtered = !m.filtered
			m.table.SetRows(m.projectList.getRows(m.filtered))
			m.table.SetCursor(0)
			return m, nil
		case "enter":
			projectName := m.table.SelectedRow()[0]
			framesRange := m.table.SelectedRow()[2]
			if strings.Contains(framesRange, "?") {
				framesRange = ""
			}

			c := exec.Command("./run.sh", m.bucketName+"/"+projectName, framesRange)
			return m, tea.ExecProcess(c, func(err error) tea.Msg {
				return renderFinishedMsg{err}
			})
		}

	case tea.MouseMsg:
		switch msg.Type {
		case tea.MouseWheelUp:
			m.table.MoveUp(1)
		case tea.MouseWheelDown:
			m.table.MoveDown(1)
		}

	case tea.WindowSizeMsg:
		m.windowSize = msg
		m.table.SetWidth(msg.Width)
		m.progressTable.SetWidth(msg.Width)
		m.table.SetHeight(m.height())

	case *projectList:
		m.projectList = msg
		m.errors = msg.errors
		m.table.SetColumns(msg.columns)
		m.table.SetRows(msg.getRows(m.filtered))
		m.table.SetHeight(m.height())

	case renderFinishedMsg:
		m.renderError = msg

		m.projectList = nil
		return m, func() tea.Msg {
			return fetchProjectList(m.client, m.bucketName)
		}

	case spinner.TickMsg:
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	}

	return m, cmd
}

var baseStyle = lipgloss.NewStyle().
	BorderStyle(lipgloss.NormalBorder()).
	BorderForeground(lipgloss.Color("240"))

func (m projectModel) View() string {
	view := baseStyle.Render(m.table.View())

	if m.projectList != nil {
		m.progressTable.SetRows([]table.Row{
			{
				fmt.Sprintf("%d", m.projectList.totalFrames),
				fmt.Sprintf("%d", m.projectList.doneFrames),
				fmt.Sprintf("%d", m.projectList.totalFrames-m.projectList.doneFrames),
				fmt.Sprintf("%0.3d%%", int(math.Floor(float64(m.projectList.doneFrames)/float64(m.projectList.totalFrames)*100))),
			},
		})

		view += "\n" + baseStyle.Render(m.progressTable.View())
	}

	if m.renderError.error != nil {
		view += "\n" + m.renderError.Error()
	}

	if m.projectList == nil {
		spinView := fmt.Sprintf("\n\n   %s Loading projects... press q to quit\n\n", m.spinner.View())
		if len(m.table.Rows()) == 0 {
			return spinView
		} else {
			view += spinView
		}
	} else {
		view += "\n" + strings.Join(m.errors, "\n")
	}

	return view
}

func newProjectModel(client *minio.Client, bucketName string) tea.Model {
	t := table.New(
		table.WithFocused(true),
	)

	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("240")).
		BorderBottom(true).
		Bold(false)
	s.Selected = s.Selected.
		Foreground(lipgloss.Color("229")).
		Background(lipgloss.Color("57")).
		Bold(false)
	t.SetStyles(s)

	pt := table.New()
	ptColumns := []table.Column{
		{Title: "Frames Total"},
		{Title: "Frames Done"},
		{Title: "Frames TODO"},
		{Title: "Progress"},
	}
	for i := range ptColumns {
		ptColumns[i].Width = len(ptColumns[i].Title)
	}
	pt.SetColumns(ptColumns)
	pt.SetHeight(1)
	pts := table.Styles{
		Header:   s.Header.Copy(),
		Cell:     s.Cell.Copy(),
		Selected: s.Selected.Copy(),
	}
	pts.Selected.UnsetBackground()
	pts.Selected.UnsetForeground()
	pt.SetStyles(pts)

	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))

	//eventChannel := client.ListenBucketNotification(context.Background(), bucketName, "", "", []string{
	//	"s3:ObjectCreated:*",
	//})

	return projectModel{
		table:         t,
		client:        client,
		spinner:       sp,
		progressTable: pt,
		server:        new(gotmux.Server),
		bucketName:    bucketName,
	}
}

type projectList struct {
	projects    map[string]*projectInfo
	rows        []table.Row
	columns     []table.Column
	errors      []string
	totalFrames int
	doneFrames  int
}

func (pl *projectList) getRows(f bool) []table.Row {
	var rows []table.Row
	for _, row := range pl.rows {
		if f && row[4] == "0" {
			continue
		}

		rows = append(rows, row)
	}
	return rows
}

func (pl *projectList) Project(s string) *projectInfo {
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
	return fmt.Sprintf("%d", max(p.FramesCount()-p.frameInfos.count, 0))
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
		if strings.HasPrefix(k, "missingImages") {
			files := strings.Split(v, "/_/")

			var out []string
			for _, file := range files {
				out = append(out, filepath.Base(file))
			}
			return strings.Join(out, "\n")
		}
	}
	return "????"
}

func fetchProjectList(client *minio.Client, bucketName string) *projectList {
	ctx := context.Background()
	objects := client.ListObjects(ctx, bucketName, minio.ListObjectsOptions{
		WithMetadata: true,
		Recursive:    true,
	})

	pl := &projectList{
		projects: make(map[string]*projectInfo),
	}

	for object := range objects {
		pl.addObject(object)
	}

	pl.build()

	return pl
}

func (pl *projectList) addObject(object minio.ObjectInfo) {
	dir, file := filepath.Split(object.Key)
	dir = strings.TrimSuffix(dir, "/")

	// A non-empty dir means we are working with the project output.
	if dir != "" {
		p := pl.Project(dir)

		p.frameInfos.count++
		p.frameInfos.size += uint64(object.Size)
		return
	}

	if !strings.HasSuffix(file, ".blend") {
		return
	}

	p := pl.Project(filename(file))
	p.blendSize = uint64(object.Size)

	p.frameRangeString = readFrameRangeTag(object.UserTags)
	p.missingImages = readMissingImages(object.UserTags)

	if err := p.parse(); err != nil {
		pl.errors = append(pl.errors, fmt.Sprintf("failed parsing project file: %s - %v", file, err))
	}
}

func (p *projectList) withEvents(records []notification.Event) *projectList {
	pl := p.clone()

	for _, record := range records {
		pl.addObject(minio.ObjectInfo{
			Key:          record.S3.Object.Key,
			Size:         record.S3.Object.Size,
			ETag:         record.S3.Object.ETag,
			ContentType:  record.S3.Object.ContentType,
			UserMetadata: record.S3.Object.UserMetadata,
			VersionID:    record.S3.Object.VersionID,
		})
	}

	pl.build()
	return pl
}

func (pl *projectList) clone() *projectList {
	np := &projectList{
		projects:    make(map[string]*projectInfo),
		rows:        slices.Clone(pl.rows),
		columns:     slices.Clone(pl.columns),
		errors:      slices.Clone(pl.errors),
		totalFrames: pl.totalFrames,
		doneFrames:  pl.doneFrames,
	}
	for name, info := range pl.projects {
		v := *info
		np.projects[name] = &v
	}
	return np
}

func (pl *projectList) build() {
	pl.columns = []table.Column{
		{Title: "Name"},
		{Title: "Filesize"},
		{Title: "Range"},
		{Title: "Completion"},
		{Title: "Missing Frames"},
		{Title: "Frames size"},
		{Title: "Missing Images"},
	}

	for i := range pl.columns {
		pl.columns[i].Width = len(pl.columns[i].Title)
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

		for i, s := range row {
			// dynamically set the row width to the fitting value
			pl.columns[i].Width = max(pl.columns[i].Width, len(s))
		}

		pl.doneFrames += pi.frameInfos.count
		pl.totalFrames += max(pi.FramesCount(), pi.frameInfos.count)
		pl.rows = append(pl.rows, row)
	}

	slices.SortFunc(pl.rows, func(a, b table.Row) int {
		return cmp.Compare(a[rowIndexName], b[rowIndexName])
	})
}
