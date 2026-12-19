package tui

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/tphx37/utuimp/internal/i18n"
	"github.com/tphx37/utuimp/internal/player"
	"github.com/tphx37/utuimp/internal/tui/styles"
)

// tvNextServiceMsg asks App to switch to the next visible service tab.
type tvNextServiceMsg struct{ delta int }

type tvAction struct {
	icon  string
	label string

	key  string
	kind string
}

func (m *Model) tvActions() []tvAction {
	playIcon, playLabel := "▶", i18n.T("Play")
	if m.playerState.Playing {
		playIcon, playLabel = "Ⅱ", i18n.T("Pause")
	}
	favIcon, favLabel := "♡", i18n.T("Favorite")
	if m.isTrackFavorite(m.playerState.Track) {
		favIcon, favLabel = "♥", i18n.T("Favorited")
	}
	volPct := fmt.Sprintf("%d%%", int(m.playerState.Volume*100+0.5))
	muteLabel := i18n.T("Mute") + " (" + volPct + ")"
	if m.preMuteVol >= 0 {
		muteLabel = i18n.T("Unmute")
	}
	return []tvAction{
		{icon: playIcon, label: playLabel, key: "space", kind: "play"},
		{icon: "»", label: i18n.T("Next Track"), key: "n", kind: "next"},
		{icon: "«", label: i18n.T("Previous Track"), key: "p", kind: "prev"},
		{icon: favIcon, label: favLabel, key: "f", kind: "fav"},
		{icon: "/", label: i18n.T("Search"), key: "/", kind: "search"},
		{icon: "▤", label: i18n.T("Library"), key: "l", kind: "library"},
		{icon: "≡", label: i18n.T("Queue"), key: "q", kind: "queue"},
		{icon: "♪", label: i18n.T("Lyrics"), key: "y", kind: "lyrics"},
		{icon: "◉", label: i18n.T("Feed / Radio"), key: "F", kind: "feed"},
		{icon: "◈", label: i18n.T("Visualizer"), key: "V", kind: "viz"},
		{icon: "−", label: i18n.T("Quieter"), kind: "quieter"},
		{icon: "+", label: i18n.T("Louder"), kind: "louder"},
		{icon: "♪", label: muteLabel, kind: "vol"},
		{icon: "»", label: i18n.T("Next Service"), kind: "service_next"},
		{icon: "«", label: i18n.T("Previous Service"), kind: "service_prev"},
		{icon: "≡", label: i18n.T("Settings"), key: ",", kind: "settings"},
	}
}

func (m *Model) handleTVKey(k string) (tea.Cmd, bool) {
	if !m.tvMode || m.mode != modeNormal || m.debugView {
		return nil, false
	}
	if m.tvModeQueue {
		if k == "esc" || k == "backspace" {
			m.tvModeQueue = false
			m.coverQueueOpen = false
			m.queueMiniCursor = -1
			m.tvMenuOpen = true
			return nil, true
		}
		return nil, false
	}
	if !m.tvMenuOpen {
		// While Lyrics/home is shown in --tv mode, OK/Enter, Up/Down, Esc/Back, or m opens TV Actions.
		onHome := m.activePanel < 0 || (m.panels[m.activePanel] == m.lyricsP && !m.lyricsP.m.PickerOpen())
		if !onHome {
			return nil, false
		}
		switch k {
		case "up", "down", "enter", "esc", "backspace", "m":
			m.tvMenuOpen = true
			m.activePanel = -1
			return nil, true
		case "left":
			return m.seekRelative(-m.seekStep()), true
		case "right":
			return m.seekRelative(m.seekStep()), true
		}
		return nil, false
	}
	if k == "esc" || k == "backspace" {
		m.tvMenuOpen = false
		return m.coverHome(), true
	}
	actions := m.tvActions()
	if m.tvCursor < 0 || m.tvCursor >= len(actions) {
		m.tvCursor = 0
	}
	_, right, _ := m.coverDims()
	cols := tvColumns(right - 4)
	switch k {
	case "up", "k":
		m.tvCursor = (m.tvCursor + len(actions) - cols) % len(actions)
		return nil, true
	case "down", "j":
		m.tvCursor = (m.tvCursor + cols) % len(actions)
		return nil, true
	case "left", "right":
		step := 1
		if k == "left" {
			step = -1
		}
		m.tvCursor = (m.tvCursor + step + len(actions)) % len(actions)
		return nil, true
	case "enter", "space":
		return m.execTVAction(m.tvCursor), true
	}
	return nil, false
}

func (m *Model) execTVAction(idx int) tea.Cmd {
	actions := m.tvActions()
	if idx < 0 || idx >= len(actions) {
		return nil
	}
	a := actions[idx]
	switch a.kind {
	case "play", "next", "prev":
		cmd, _ := m.playbackKey(a.key)
		return cmd
	case "quieter":
		return m.adjustVolume(-m.volumeStep())
	case "louder":
		return m.adjustVolume(m.volumeStep())
	case "fav":
		cmd, _ := m.playbackKey("f")
		return cmd
	case "service_next":
		return func() tea.Msg { return tvNextServiceMsg{delta: 1} }
	case "service_prev":
		return func() tea.Msg { return tvNextServiceMsg{delta: -1} }
	case "vol":
		return m.executeCommand("mute")
	case "queue":
		m.tvMenuOpen = false
		m.tvModeQueue = true
		m.coverQueueOpen = true
		if len(m.queueTracks) > 0 {
			m.queueMiniCursor = 0
		}
		m.activePanel = -1
		return nil
	case "lyrics":
		m.tvMenuOpen = false
		m.tvModeQueue = false
		m.coverPlain = false
		if m.cfg != nil {
			m.cfg.CoverHideLyrics = false
		}
		return m.openLyricsPanel()
	default:
		if a.key != "" {
			m.tvMenuOpen = false
			return m.triggerKey(a.key)
		}
	}
	return nil
}

func (m *Model) seekRelative(delta time.Duration) tea.Cmd {
	t := m.playerState.Track
	if t == nil {
		return nil
	}
	target := max(0, m.smoothPosition()+delta)
	if t.Duration > 0 && target > t.Duration {
		target = t.Duration
	}
	if m.lines != nil {
		dir := 1.0
		if delta < 0 {
			dir = -1.0
		}
		m.lines.touch(touchSeek, dir)
	}
	m.playerState.Position = target
	m.stateAt = time.Now()
	return m.playerCmd(func(p player.Player) error { return p.Seek(target) })
}

func tvColumns(width int) int {
	if width >= 44 {
		return 2
	}
	return 1
}

func (m *Model) renderTVPanel(w, h, x, y int) []string {
	actions := m.tvActions()
	if m.tvCursor < 0 || m.tvCursor >= len(actions) {
		m.tvCursor = 0
	}
	lines := make([]string, h)
	cols := tvColumns(w)
	rows := (len(actions) + cols - 1) / cols
	gap := 2
	cell := min(29, max(1, (w-gap*(cols-1))/cols))
	width := cell*cols + gap*(cols-1)
	margin := max(0, (w-width)/2)
	pad := strings.Repeat(" ", margin)
	top := 0
	if h >= 3 {
		top = 1
		if h >= rows+4 {
			top = max(2, (h-rows-2)/2)
		}
		title := i18n.T("TV Remote Actions")
		lines[top-1] = pad + styles.Header.Render(ansi.Truncate(title, width, "…"))
	}
	// Separate playback, browsing and audio controls, never individual rows.
	groups := h >= top+rows+2
	start := min(max(0, m.tvCursor/cols-(h-top)/2), max(0, rows-(h-top)))
	line := top
	for r := start; r < rows && line < h; r++ {
		if groups && (r*cols == 4 || r*cols == 10) {
			lines[line] = pad + styles.QueueItemMuted.Render(strings.Repeat("─", width))
			line++
		}
		lines[line] = pad
		for col := range cols {
			i := r*cols + col
			if i >= len(actions) {
				break
			}
			a := actions[i]
			st := lipgloss.NewStyle().Foreground(styles.ColorFg)
			icon := styles.QueueItemMuted.Render(padRight(a.icon, 3))
			text := ansi.Truncate(a.label, max(1, cell-5), "…")
			label := " " + icon + st.Render(text)
			if i == m.tvCursor {
				label = lipgloss.NewStyle().Bold(true).Foreground(styles.ColorBorderFocus).Reverse(true).Render(" " + padRight(a.icon, 3) + text + " ")
			}
			if col > 0 {
				lines[line] += strings.Repeat(" ", gap)
			}
			lines[line] += padRight(label, cell)
			m.addZone("tv:action", x+margin+col*(cell+gap), y+line, cell, 1, i)
		}
		line++
	}
	return lines
}
