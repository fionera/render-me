package main

import (
	"context"
	"fmt"
	"math"
	"net"
	"os/exec"
	"strings"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	gotmux "github.com/jubnzv/go-tmux"

	"github.com/fionera/render-me/internal"
	"github.com/fionera/render-me/internal/blender"
	"github.com/fionera/render-me/internal/infosock"
	"github.com/fionera/render-me/internal/storage"
)

type projectModel struct {
	storageClient *storage.Client

	table         table.Model
	progressTable table.Model
	spinner       spinner.Model

	lastWindowSize         tea.WindowSizeMsg
	filtered               bool
	renderUnavailableError error

	projectList      *storage.ProjectList
	infoSockListener net.Listener
	infoSock         <-chan infosock.Event
}

func (m projectModel) tableHeight() int {
	height := m.lastWindowSize.Height
	height -= 5 // progress table
	height -= 5 // table borders + header

	if m.projectList != nil {
		height -= len(m.projectList.Errors())
	}

	return height
}

func (m projectModel) Init() tea.Cmd {
	return tea.Batch(
		m.fetchProjectList,
		m.checkForRender(),
		m.spinner.Tick,
	)
}

type tableDataMsg struct {
	columns []table.Column
	rows    []table.Row
}

func (m projectModel) updateTable() tea.Msg {
	if m.projectList == nil {
		return nil
	}

	columns, rows := m.projectList.Data(m.filtered)
	return tableDataMsg{columns, rows}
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
			if m.projectList == nil {
				return m, nil
			}

			m.projectList = nil
			return m, m.fetchProjectList
		case "f":
			m.filtered = !m.filtered
			return m, m.updateTable
		case "enter":
			if m.projectList == nil {
				return m, nil
			}

			if m.renderUnavailableError != nil {
				return internal.PopupModel{
					Background: m,
					Message:    fmt.Sprintf("Rendering unavailable:\n%v", m.renderUnavailableError),
				}, nil
			}

			return m, tea.Batch(
				m.startRender(m.table.SelectedRow()),
				m.startInfoSock(),
			)
		}

	case tea.MouseMsg:
		switch msg.Type {
		case tea.MouseWheelUp:
			m.table.MoveUp(1)
		case tea.MouseWheelDown:
			m.table.MoveDown(1)
		}

	case tea.WindowSizeMsg:
		m.lastWindowSize = msg
		m.table.SetWidth(msg.Width)
		m.progressTable.SetWidth(msg.Width)
		m.table.SetHeight(m.tableHeight())

	case renderFinishedMsg:
		if msg.error != nil {
			return internal.PopupModel{
				Background: m,
				Message:    fmt.Sprintf("Rendering exited with error:\n%v", msg.error),
			}, m.fetchProjectList
		}

	case renderingNotAvailableMsg:
		m.renderUnavailableError = msg

	case tableDataMsg:
		m.table.SetColumns(msg.columns)
		m.table.SetRows(msg.rows)
		m.table.SetHeight(m.tableHeight())

	case *storage.ProjectList:
		m.projectList = msg
		return m, m.updateTable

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
				fmt.Sprintf("%d", m.projectList.TotalFrames),
				fmt.Sprintf("%d", m.projectList.DoneFrames),
				fmt.Sprintf("%d", m.projectList.TotalFrames-m.projectList.DoneFrames),
				fmt.Sprintf("%0.3d%%", int(math.Floor(float64(m.projectList.DoneFrames)/float64(m.projectList.TotalFrames)*100))),
			},
		})

		view += "\n" + baseStyle.Render(m.progressTable.View())
	}

	if m.projectList == nil {
		spinView := fmt.Sprintf("\n\n   %s Loading projects... press q to quit\n\n", m.spinner.View())
		if len(m.table.Rows()) == 0 {
			return spinView
		} else {
			view += spinView
		}
	} else {
		view += "\n" + strings.Join(m.projectList.Errors(), "\n")
	}

	return view
}

func newProjectModel(c *storage.Client) projectModel {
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

	return projectModel{
		storageClient: c,
		table:         t,
		spinner:       sp,
		progressTable: pt,
	}
}

func (m projectModel) fetchProjectList() tea.Msg {
	return m.storageClient.FetchProjectList(context.Background())
}

type renderingNotAvailableMsg error

func anyToMsg(v any) func() tea.Msg {
	return func() tea.Msg {
		return v
	}
}

type renderFinishedMsg struct {
	error
}

func (m projectModel) checkForRender() tea.Cmd {
	if _, err := exec.LookPath("tmux"); err != nil {
		// tmux is not available
		return anyToMsg(renderingNotAvailableMsg(err))
	}

	if _, err := exec.LookPath("blender"); err != nil {
		// blender is not available
		return anyToMsg(renderingNotAvailableMsg(err))
	}

	ts := new(gotmux.Server)
	hasSession, err := ts.HasSession(sessionName)
	if err != nil {
		return anyToMsg(renderingNotAvailableMsg(err))
	}

	if hasSession {
		return m.attachTmux()
	}

	if !gotmux.IsInsideTmux() {
		return anyToMsg(renderingNotAvailableMsg(fmt.Errorf("not inside tmux")))
	}

	// We are inside tmux and there is no existing session, so let's rename it.
	name, err := gotmux.GetAttachedSessionName()
	if err != nil {
		return anyToMsg(renderingNotAvailableMsg(err))
	}

	if err := exec.Command("tmux", "rename-session", "-t", name, sessionName).Run(); err != nil {
		return anyToMsg(renderingNotAvailableMsg(err))
	}

	return nil
}

func (m projectModel) attachTmux() tea.Cmd {
	if !gotmux.IsInsideTmux() {
		return tea.ExecProcess(exec.Command("tmux", "attach-session", "-t", sessionName), func(err error) tea.Msg {
			return renderFinishedMsg{err}
		})
	}

	// If run inside tmux, switch the current session to the new one.
	name, err := gotmux.GetAttachedSessionName()
	if err != nil {
		return nil
	}

	if name == sessionName {
		return nil
	}

	return tea.Batch(
		tea.ExecProcess(exec.Command("tmux", "switch-client", "-t", sessionName), nil),
		tea.ExecProcess(exec.Command("tmux", "kill-session", "-t", name), nil),
	)
}

func (m projectModel) startRender(row table.Row) tea.Cmd {
	if err := exec.Command("tmux", "set", "-g", "pane-border-status", "top").Run(); err != nil {
		return anyToMsg(renderingNotAvailableMsg(err))
	}

	s := gotmux.Session{Name: sessionName}
	windows, err := s.ListWindows()
	if err != nil {
		return anyToMsg(renderingNotAvailableMsg(err))
	}

	if len(windows) != 1 {
		return anyToMsg(renderingNotAvailableMsg(fmt.Errorf("invalid tmux state. please restart")))
	}

	window := windows[0]
	window.Name = sessionName
	if err := exec.Command("tmux", "rename-window", "-t", fmt.Sprintf("@%d", window.Id), window.Name).Run(); err != nil {
		return anyToMsg(renderingNotAvailableMsg(err))
	}

	panes, err := window.ListPanes()
	if err != nil {
		return anyToMsg(renderingNotAvailableMsg(err))
	}

	if len(panes) == 1 {
		if err := exec.Command("tmux", "split-window", "-vb", "-t", fmt.Sprintf("@%d", window.Id)).Run(); err != nil {
			return anyToMsg(renderingNotAvailableMsg(err))
		}
	} else if len(panes) != 2 {
		return anyToMsg(renderingNotAvailableMsg(fmt.Errorf("invalid tmux state. please restart")))
	}

	panes, err = window.ListPanes()
	if err != nil {
		return anyToMsg(renderingNotAvailableMsg(err))
	}

	var appPane, blenderPane gotmux.Pane
	for _, pane := range panes {
		if pane.Active {
			blenderPane = pane
		} else {
			appPane = pane
		}
	}

	// The app pane always has the lower id. Ugly hack,
	// but I don't have the motivation for a better fix.
	if appPane.ID > blenderPane.ID {
		blenderPane, appPane = appPane, blenderPane
	}

	if err := appPane.Select(); err != nil {
		return anyToMsg(renderingNotAvailableMsg(err))
	}

	args := blender.Args{
		PythonExpression: blender.InfoAndCleanupScript,
		Format:           "PNG",
		Range:            "1..10",
		RenderOutput:     "//######",
	}

	projectName := row[0]
	cmd := "blender " + strings.Join(args.ToArguments(projectName+".blend"), " ")

	if err := blenderPane.RunCommand(cmd); err != nil {
		return anyToMsg(renderingNotAvailableMsg(err))
	}

	return nil
}

func (m projectModel) startInfoSock() tea.Cmd {
	if m.infoSockListener != nil {
		return nil
	}

	var err error
	m.infoSockListener, err = net.Listen("unix", blender.InfoSocketPath)
	if err != nil {
		return anyToMsg(renderingNotAvailableMsg(err))
	}
	m.infoSock = infosock.New(m.infoSockListener)

	return nil
}

func (m projectModel) filter(model tea.Model, msg tea.Msg) tea.Msg {
	switch msg.(type) {
	case tea.QuitMsg:
		if m.infoSockListener != nil {
			m.infoSockListener.Close()
		}
	}

	return msg
}
