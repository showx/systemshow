package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/showx/systemshow/internal/analyzer"
	"github.com/showx/systemshow/internal/collector"
	"github.com/showx/systemshow/internal/model"
)

type viewMode int

const (
	viewAll viewMode = iota
	viewBootEnabled
	viewCanEnable
)

var viewLabels = []string{"全部", "开机自启", "可启用"}

type tickMsg struct{}
type dataMsg struct {
	snap  *model.Snapshot
	stats model.Stats
	err   error
}

// Options TUI 运行参数。
type Options struct {
	Filter      collector.Filter
	Refresh     time.Duration
	InitialSnap *model.Snapshot
}

// Run 启动交互式终端可视化。
func Run(opts Options) error {
	if opts.Refresh <= 0 {
		opts.Refresh = 3 * time.Second
	}
	m := newModel(opts)
	p := tea.NewProgram(m, tea.WithAltScreen())
	_, err := p.Run()
	return err
}

type tuiModel struct {
	opts       Options
	table      table.Model
	stats      model.Stats
	snap       *model.Snapshot
	allRows    []table.Row
	err        error
	ready      bool
	width      int
	height     int
	loading    bool
	view       viewMode
	nameFilter string
}

func newModel(opts Options) tuiModel {
	columns := []table.Column{
		{Title: "UNIT", Width: 28},
		{Title: "ACTIVE", Width: 10},
		{Title: "SUB", Width: 10},
		{Title: "ENABLE", Width: 12},
		{Title: "BOOT", Width: 5},
		{Title: "DESCRIPTION", Width: 32},
	}

	t := table.New(
		table.WithColumns(columns),
		table.WithFocused(true),
		table.WithHeight(14),
	)

	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("240")).
		BorderBottom(true).
		Bold(true)
	s.Selected = s.Selected.
		Foreground(lipgloss.Color("229")).
		Background(lipgloss.Color("57")).
		Bold(false)
	t.SetStyles(s)

	m := tuiModel{
		opts:    opts,
		table:   t,
		loading: true,
		view:    viewBootEnabled,
	}
	if opts.InitialSnap != nil {
		m.applySnapshot(opts.InitialSnap)
	}
	return m
}

func (m tuiModel) Init() tea.Cmd {
	return tea.Batch(m.fetch(), tickAfter(m.opts.Refresh))
}

func tickAfter(d time.Duration) tea.Cmd {
	return tea.Tick(d, func(t time.Time) tea.Msg {
		return tickMsg{}
	})
}

func (m tuiModel) fetch() tea.Cmd {
	return func() tea.Msg {
		snap, err := collector.Collect(collector.Filter{})
		if err != nil {
			return dataMsg{err: err}
		}
		return dataMsg{snap: snap, stats: analyzer.Compute(snap)}
	}
}

func (m *tuiModel) applySnapshot(snap *model.Snapshot) {
	m.snap = snap
	m.stats = analyzer.Compute(snap)
	m.allRows = servicesToRows(snap.Services)
	m.applyViewFilter()
	m.loading = false
	m.ready = true
}

func servicesToRows(services []model.Service) []table.Row {
	rows := make([]table.Row, 0, len(services))
	for _, s := range services {
		boot := "-"
		if s.BootEnabled {
			boot = "✓"
		}
		desc := s.Description
		if len(desc) > 30 {
			desc = desc[:27] + "..."
		}
		rows = append(rows, table.Row{
			s.Name,
			empty(s.ActiveState),
			empty(s.SubState),
			empty(s.EnableState),
			boot,
			desc,
		})
	}
	return rows
}

func (m *tuiModel) applyViewFilter() {
	filtered := make([]table.Row, 0, len(m.allRows))
	for i, row := range m.allRows {
		svc := m.snap.Services[i]
		switch m.view {
		case viewBootEnabled:
			if !svc.BootEnabled {
				continue
			}
		case viewCanEnable:
			if !svc.CanEnable {
				continue
			}
		}
		if m.nameFilter != "" && !strings.Contains(strings.ToLower(svc.Name), strings.ToLower(m.nameFilter)) {
			continue
		}
		filtered = append(filtered, row)
	}
	m.table.SetRows(filtered)
}

func empty(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

func (m tuiModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		tableHeight := msg.Height - 8
		if tableHeight < 6 {
			tableHeight = 6
		}
		m.table.SetHeight(tableHeight)
		return m, nil

	case tickMsg:
		return m, tea.Batch(m.fetch(), tickAfter(m.opts.Refresh))

	case dataMsg:
		if msg.err != nil {
			m.err = msg.err
			m.loading = false
			return m, nil
		}
		m.err = nil
		m.applySnapshot(msg.snap)
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "esc", "ctrl+c":
			return m, tea.Quit
		case "r":
			m.loading = true
			return m, m.fetch()
		case "1":
			m.view = viewAll
			m.applyViewFilter()
			return m, nil
		case "2":
			m.view = viewBootEnabled
			m.applyViewFilter()
			return m, nil
		case "3":
			m.view = viewCanEnable
			m.applyViewFilter()
			return m, nil
		case "tab":
			m.view = (m.view + 1) % 3
			m.applyViewFilter()
			return m, nil
		}
	}

	var cmd tea.Cmd
	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

func (m tuiModel) View() string {
	if m.err != nil {
		return errorStyle.Render(fmt.Sprintf("Error: %v\n\nPress q to quit.", m.err))
	}

	header := titleStyle.Render("systemshow — systemd 服务")
	if m.loading && !m.ready {
		header += "  " + dimStyle.Render("loading...")
	}

	statsLine := fmt.Sprintf(
		"总计 %d | 开机自启 %d | 可启用 %d | 运行中 %d | 失败 %d",
		m.stats.Total, m.stats.BootEnabled, m.stats.CanEnable, m.stats.Active, m.stats.Failed,
	)

	viewLine := "视图: "
	for i, label := range viewLabels {
		if viewMode(i) == m.view {
			viewLine += activeTabStyle.Render(label) + "  "
		} else {
			viewLine += dimStyle.Render(label) + "  "
		}
	}

	help := dimStyle.Render("1/2/3 切换视图 | Tab 循环 | r 刷新 | q 退出 | ↑↓ 浏览")

	return lipgloss.JoinVertical(lipgloss.Left,
		header,
		dimStyle.Render(statsLine),
		viewLine,
		m.table.View(),
		help,
	)
}

var (
	titleStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("86"))
	dimStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	errorStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	activeTabStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("229")).Background(lipgloss.Color("57")).Padding(0, 1)
)
