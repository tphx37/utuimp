package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/tphx37/utuimp/internal/i18n"
	"github.com/tphx37/utuimp/internal/tui/styles"
)

type touchButton struct {
	id    string
	label string
}

func (m *Model) touchRows() int {
	if !m.touchMode {
		return 0
	}
	return 2
}

func (m *Model) contextActions() []touchMoreItem {
	switch {
	case m.mode == modeSearch:
		return []touchMoreItem{{"playnext", i18n.T("Play next")}, {"append", i18n.T("Add to queue")}}
	case m.touchBtnActive("queue") && m.queueMiniCursor >= 0:
		return []touchMoreItem{{"raise", i18n.T("Move up")}, {"lower", i18n.T("Move down")}, {"promote", i18n.T("Play next")}, {"remove", i18n.T("Remove")}}
	case m.touchBtnActive("library") && m.library.m.ShowingPlaylists():
		return []touchMoreItem{{"newlist", i18n.T("New playlist")}, {"rename", i18n.T("Rename")}, {"delete", i18n.T("Delete")}}
	case m.touchBtnActive("library") || m.touchBtnActive("feed") || m.activePanel >= 0 && m.panels[m.activePanel] == m.historyP:
		return []touchMoreItem{{"playnext", i18n.T("Play next")}, {"append", i18n.T("Add to queue")}}
	case m.activePanel >= 0 && m.panels[m.activePanel] == m.eqP:
		return []touchMoreItem{{"prevband", i18n.T("Previous band")}, {"nextband", i18n.T("Next band")}, {"resetband", i18n.T("Reset band")}, {"reseteq", i18n.T("Reset all")}}
	}
	return nil
}

func (m *Model) touchButtons(w int) [][]touchButton {
	play := "▶"
	if m.playerState.Playing {
		play = "Ⅱ"
	}
	controls := []touchButton{{"back", "← " + i18n.T("Back")}, {"prev", "|◀"}, {"play", play}, {"next", "▶|"}, {"up", "▲"}, {"down", "▼"}, {"enter", "OK"}, {"songmenu", "i"}, {"more", "… " + i18n.T("More")}}
	if w < 72 {
		controls[0].label = "←"
		controls[len(controls)-1].label = "…"
	}
	nav := []touchButton{{"search", i18n.T("Search")}, {"library", i18n.T("Library")}, {"queue", i18n.T("Queue")}, {"lyrics", i18n.T("Lyrics")}, {"feed", i18n.T("Feed")}, {"settings", i18n.T("Settings")}}
	if w < 60 {
		nav = nav[:4]
	}
	return [][]touchButton{controls, nav}
}

func (m *Model) touchBtnActive(id string) bool {
	switch id {
	case "queue":
		return m.activePanel < 0 && m.mode == modeNormal && !m.debugView && (!m.coverView || m.coverQueueOpen)
	case "search":
		return m.mode == modeSearch
	case "library":
		return m.activePanel >= 0 && m.panels[m.activePanel] == m.library
	case "lyrics":
		return m.mode == modeNormal && !m.debugView && m.activePanel == m.lyricsPanelIdx() && !m.coverPlain
	case "feed":
		return m.activePanel >= 0 && m.panels[m.activePanel] == m.feedP
	case "settings":
		return m.activePanel >= 0 && m.panels[m.activePanel] == m.settingsP
	case "more":
		return m.touchMoreOpen
	}
	return false
}

// Use the same cell boundaries for drawing and hit testing.
func (m *Model) renderTouchBar(w, y int) string {
	var rows []string
	for row, buttons := range m.touchButtons(w) {
		var line strings.Builder
		for i, b := range buttons {
			x, end := i*w/len(buttons), (i+1)*w/len(buttons)
			width := end - x
			if width < 1 {
				continue
			}
			id := "touch:" + b.id
			st := lipgloss.NewStyle().Width(width).Align(lipgloss.Center).Foreground(styles.ColorFg)
			if b.id == "up" || b.id == "down" || b.id == "enter" {
				st = st.Foreground(styles.ColorMuted)
			}
			switch {
			case m.isPressed(id) || m.touchBtnActive(b.id):
				st = st.Bold(true).Foreground(styles.ColorBorderFocus).Reverse(true)
			case m.isHovered(id):
				st = st.Underline(true).Foreground(styles.ColorBorderFocus)
			case b.id == "play" || b.id == "more":
				st = st.Bold(true).Foreground(styles.ColorBorderFocus)
			}
			line.WriteString(st.Render(ansi.Truncate(b.label, width, "…")))
			m.addZone(id, x, y+row, width, 1, i)
		}
		rows = append(rows, line.String())
	}
	return strings.Join(rows, "\n")
}

func (m *Model) handleTouchBtn(id string) tea.Cmd {
	if (m.prompt != nil || m.linkOffer != nil || m.mode == modePlaylistPicker || m.songMenu != nil) && id != "touch:back" && id != "touch:up" && id != "touch:down" && id != "touch:enter" && id != "touch:prev" && id != "touch:next" && id != "touch:play" {
		return nil
	}
	if m.touchMoreOpen && id != "touch:back" && id != "touch:more" && id != "touch:up" && id != "touch:down" && id != "touch:enter" {
		m.touchMoreOpen = false
	}
	switch id {
	case "touch:translate", "touch:language", "touch:source":
		m.mode = modeNormal
		m.debugView = false
		m.coverQueueOpen = false
		m.coverPlain = false
		m.cfg.CoverHideLyrics = false
		if m.lyricsP.m.PickerOpen() {
			m.lyricsP.m.Back()
		}
		open := m.openLyricsPanel()
		key := map[string]string{"touch:translate": "t", "touch:language": "T", "touch:source": "c"}[id]
		return tea.Batch(open, m.lyricsP.m.Update(tea.KeyPressMsg{Code: rune(key[0]), Text: key}))
	case "touch:playnext":
		return m.handleKey(tea.KeyPressMsg{Code: tea.KeyTab})
	case "touch:append":
		return m.handleKey(tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift})
	case "touch:refresh":
		if m.touchBtnActive("feed") {
			return m.forwardToActivePanel(tea.KeyPressMsg{Code: 'r', Text: "r"})
		}
		if m.serviceKey == "local" {
			return m.refreshLocalCmd()
		}
		return nil
	case "touch:root":
		return m.triggerKey("L")
	case "touch:newlist", "touch:rename", "touch:delete":
		cmd, _ := m.libraryPlaylistKey(map[string]string{"touch:newlist": "c", "touch:rename": "r", "touch:delete": "d"}[id])
		return cmd
	case "touch:songmenu":
		return m.openSongMenu()
	case "touch:prevband", "touch:nextband":
		key := tea.KeyLeft
		if id == "touch:nextband" {
			key = tea.KeyRight
		}
		return m.handleKey(tea.KeyPressMsg{Code: key})
	case "touch:resetband":
		return m.triggerKey("0")
	case "touch:reseteq":
		return m.triggerKey("r")
	case "touch:quieter":
		return m.adjustVolume(-m.volumeStep())
	case "touch:louder":
		return m.adjustVolume(m.volumeStep())
	case "touch:mute":
		return m.executeCommand("mute")
	case "touch:raise", "touch:lower", "touch:remove", "touch:promote":
		k := map[string]string{"touch:raise": "K", "touch:lower": "J", "touch:remove": "delete", "touch:promote": "shift+tab"}[id]
		cmd, _ := m.queueOp(k, m.queueMiniCursor)
		return cmd
	case "touch:back":
		if m.touchMoreOpen {
			m.touchMoreOpen = false
			return nil
		}
		if m.vizOpen() {
			return m.closeVisualizer()
		}
		return m.handleKey(tea.KeyPressMsg{Code: tea.KeyEscape})
	case "touch:prev", "touch:play", "touch:next":
		cmd, _ := m.playbackKey(map[string]string{"touch:prev": "p", "touch:play": "space", "touch:next": "n"}[id])
		return cmd
	case "touch:up":
		return m.handleKey(tea.KeyPressMsg{Code: tea.KeyUp})
	case "touch:down":
		return m.handleKey(tea.KeyPressMsg{Code: tea.KeyDown})
	case "touch:enter":
		return m.handleKey(tea.KeyPressMsg{Code: tea.KeyEnter})
	case "touch:more":
		if m.prompt != nil || m.songMenu != nil || m.linkOffer != nil || m.mode == modePlaylistPicker {
			return nil
		}
		m.touchMoreOpen = !m.touchMoreOpen
		if m.touchMoreOpen {
			m.touchMoreIdx = 0
		}
		return nil
	}

	// Cleanly exit overlays and text-input modes before switching views so keys
	// are never typed into the search box or trapped behind a modal.
	var cmds []tea.Cmd
	m.touchMoreOpen = false
	m.songMenu = nil
	m.prompt = nil
	m.linkOffer = nil
	if m.vizOpen() {
		if c := m.closeVisualizer(); c != nil {
			cmds = append(cmds, c)
		}
	}
	m.debugView = false
	m.queueMiniCursor = -1
	m.coverQueueOpen = false
	m.tvMenuOpen = false
	m.tvModeQueue = false
	if m.mode == modeSearch || m.mode == modeCommand || m.mode == modePlaylistPicker {
		m.mode = modeNormal
	}

	var cmd tea.Cmd
	switch id {
	case "touch:lyrics":
		if m.lyricsP.m.PickerOpen() {
			m.lyricsP.m.Back()
		}
		if m.touchBtnActive("lyrics") {
			cmd = m.toggleCoverLyrics()
		} else {
			m.coverPlain = false
			m.cfg.CoverHideLyrics = false
			cmd = m.openLyricsPanel()
		}
	case "touch:queue":
		m.debugView = false
		m.activePanel = -1
		if m.coverView {
			m.coverQueueOpen = true
		}
		if m.tvMode {
			m.tvModeQueue = true
		}
	case "touch:search":
		m.activePanel = -1
		m.mode = modeSearch
		m.searchCursor = len([]rune(m.searchQuery))
	case "touch:library":
		cmd = m.triggerKey("l")
	case "touch:feed":
		cmd = m.triggerKey("F")
	case "touch:viz":
		cmd = m.triggerKey("V")
	case "touch:settings":
		cmd = m.triggerKey(",")
	}
	if cmd != nil {
		cmds = append(cmds, cmd)
	}
	return tea.Batch(cmds...)
}

type touchMoreItem struct {
	id    string
	label string
}

func (m *Model) touchMoreItems() []touchMoreItem {
	fav := i18n.T("Favorite")
	if m.isTrackFavorite(m.playerState.Track) {
		fav = i18n.T("Unfavorite")
	}
	mute := i18n.T("Mute")
	if m.preMuteVol >= 0 {
		mute = i18n.T("Unmute")
	}
	items := []touchMoreItem{{"translate", i18n.T("Translate")}, {"language", i18n.T("Language")}, {"source", i18n.T("Lyrics source")}, {"viz", i18n.T("Visualizer")}, {"root", i18n.T("Library home")}, {"command", i18n.T("Commands")}}
	if m.touchBtnActive("feed") || m.serviceKey == "local" {
		items = append(items, touchMoreItem{"refresh", i18n.T("Refresh")})
	}
	items = append(items, m.contextActions()...)
	if m.width < 60 {
		items = append(items, touchMoreItem{"feed", i18n.T("Feed")}, touchMoreItem{"settings", i18n.T("Settings")})
	}
	return append(items, []touchMoreItem{
		{id: "playlist", label: i18n.T("Add to playlist…")},
		{id: "history", label: i18n.T("History")},
		{id: "equalizer", label: i18n.T("Equalizer")},
		{id: "radio", label: i18n.T("Radio / Song wave")},
		{id: "repeat", label: i18n.T("Repeat")},
		{id: "shuffle", label: i18n.T("Shuffle")},
		{id: "fav", label: fav},
		{"quieter", i18n.T("Quieter")}, {"louder", i18n.T("Louder")},
		{id: "mute", label: mute},
		{id: "about", label: i18n.T("About")},
		{id: "debug", label: i18n.T("Debug logs")},
		{id: "quit", label: i18n.T("Quit")},
	}...)
}

func (m *Model) handleTouchMoreKey(k string) tea.Cmd {
	items := m.touchMoreItems()
	switch k {
	case "esc", "backspace", "q":
		m.touchMoreOpen = false
		return nil
	case "up", "k":
		if m.touchMoreIdx > 0 {
			m.touchMoreIdx--
		} else {
			m.touchMoreIdx = len(items) - 1
		}
	case "down", "j":
		m.touchMoreIdx = (m.touchMoreIdx + 1) % len(items)
	case "enter":
		return m.execTouchMore(m.touchMoreIdx)
	}
	return nil
}

func (m *Model) execTouchMore(idx int) tea.Cmd {
	items := m.touchMoreItems()
	m.touchMoreOpen = false
	if idx < 0 || idx >= len(items) {
		return nil
	}
	switch items[idx].id {
	case "history", "equalizer", "about", "debug":
		m.mode = modeNormal
		m.activePanel = -1
		m.queueMiniCursor = -1
		m.debugView = false
	}
	switch items[idx].id {
	case "root":
		m.mode = modeNormal
		m.debugView = false
		return m.triggerKey("L")
	case "command":
		m.mode = modeCommand
		m.debugView = false
		m.cmdBuf = ""
		m.cmdSuggIdx = 0
		return nil
	case "quieter", "louder", "newlist", "rename", "delete", "feed", "settings", "viz", "translate", "language", "source", "refresh", "raise", "lower", "promote", "remove", "playnext", "append", "prevband", "nextband", "resetband", "reseteq":
		return m.handleTouchBtn("touch:" + items[idx].id)
	case "playlist":
		return m.addToPlaylistTarget()
	case "history":
		return m.triggerKey("h")
	case "equalizer":
		return m.triggerKey("e")
	case "radio", "repeat", "shuffle", "fav":
		cmd, _ := m.playbackKey(map[string]string{"radio": "R", "repeat": "r", "shuffle": "s", "fav": "f"}[items[idx].id])
		return cmd
	case "mute":
		return m.executeCommand("mute")
	case "about":
		return m.triggerKey("?")
	case "debug":
		m.activePanel = -1
		m.debugView = !m.debugView
		return nil
	case "quit":
		if m.player != nil {
			_ = m.player.Close()
		}
		return tea.Quit
	}
	return nil
}

func (m *Model) touchPage(n int) (int, int) {
	size := max(1, m.height-m.touchRows()*2-6)
	start := m.touchMoreIdx / size * size
	return start, min(n, start+size)
}

func (m *Model) renderTouchMore() string {
	items := m.touchMoreItems()
	innerW := min(44, max(8, m.width-6))
	muted := styles.QueueItemMuted
	sep := muted.Render(strings.Repeat("─", innerW))
	if m.touchMoreIdx < 0 || m.touchMoreIdx >= len(items) {
		m.touchMoreIdx = 0
	}
	lines := []string{
		lipgloss.NewStyle().Bold(true).Foreground(styles.ColorBorderFocus).Render(i18n.T("More actions")),
		sep,
	}
	start, end := m.touchPage(len(items))
	for i := start; i < end; i++ {
		it := items[i]
		prefix := "   "
		if i == m.touchMoreIdx {
			prefix = " ▸ "
		}
		label := fmt.Sprintf("%s%s", prefix, truncateStr(it.label, innerW-4))
		lines = append(lines, styles.TouchRow(label, innerW, i == m.touchMoreIdx, false, false))
	}
	footer := i18n.T("◀ Back")
	if end-start < len(items) {
		footer = fmt.Sprintf("‹  %d–%d / %d  ›", start+1, end, len(items))
		footer = lipgloss.NewStyle().Width(innerW).Align(lipgloss.Center).Render(footer)
	}
	lines = append(lines, sep, muted.Render(footer))
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.ColorBorderFocus).
		Padding(0, 1).
		Width(innerW + 4).
		Render(strings.Join(lines, "\n"))
}

func (m *Model) registerTouchMoreZones(box string) {
	items := m.touchMoreItems()
	bw, bh := lipgloss.Width(box), lipgloss.Height(box)
	x := max(0, (m.width-bw)/2)
	y := max(0, (m.height-bh)/2)
	rowY := y + 3 // top border(1) + header(1) + sep(1)
	start, end := m.touchPage(len(items))
	for i := start; i < end; i++ {
		m.addZone("touchmore:item", x+1, rowY+i-start, max(1, bw-2), 1, i)
	}
	if end-start < len(items) {
		m.addZone("touchmore:prev", x+1, y+bh-2, bw/2-1, 1, max(0, start-1))
		m.addZone("touchmore:next", x+bw/2, y+bh-2, bw/2, 1, end%len(items))
		return
	}
	m.addZone("touchmore:close", x+1, y+bh-2, max(1, bw-2), 1)
}

// Keep command input visible even when the keyboard hints are hidden.
func (m *Model) touchCommands(w, h, x, y int) []string {
	lines := make([]string, h)
	if h < 1 || w < 1 {
		return lines
	}
	clearW := min(5, w)
	input := m.cmdBuf
	if lipgloss.Width(input) > w-clearW-3 {
		input = ansi.TruncateLeft(input, lipgloss.Width(input)-max(1, w-clearW-4), "…")
	}
	lines[0] = padRight(styles.KeyName.Render(": ")+input+styles.KeyName.Render("█"), w-clearW) + styles.QueueItemMuted.Render("  ×  ")
	m.addZone("cmd:clear", x+w-clearW, y, clearW, 1)
	if h < 2 {
		return lines
	}
	top := 1
	if h >= 5 {
		lines[1] = styles.Header.Render(i18n.T("Commands")) + styles.QueueItemMuted.Render("   "+i18n.T("OK to run"))
		top++
	}
	suggestions := m.commandSuggestions()
	if len(suggestions) == 0 {
		return lines
	}
	count := h - top
	if len(suggestions) > count && count > 1 {
		count--
	}
	cursor := min(max(0, m.cmdSuggIdx), len(suggestions)-1)
	start := cursor / count * count
	end := min(len(suggestions), start+count)
	for i := start; i < end; i++ {
		c := suggestions[i]
		row := top + i - start
		prefix := "  "
		if cursor == i {
			prefix = "▸ "
		}
		label := prefix + c.usage
		if w >= 44 {
			label = padRight(label, 32) + i18n.T(c.description)
		}
		hover := m.isHovered("cmd:item") && m.mouse.hoverY == y+row
		lines[row] = styles.TouchRow(ansi.Truncate(label, w, "…"), w, cursor == i, hover, false)
		m.addZone("cmd:item", x, y+row, w, 1, i)
	}
	if count < h-top {
		lines[h-1] = styles.KeyName.Render(centerStr(fmt.Sprintf("‹   %d–%d / %d   ›", start+1, end, len(suggestions)), w))
		m.addZone("cmd:page", x, y+h-1, w/2, 1, (start+len(suggestions)-1)%len(suggestions))
		m.addZone("cmd:page", x+w/2, y+h-1, w-w/2, 1, end%len(suggestions))
	}
	return lines
}
