package tui

import (
	"math"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/tphx37/utuimp/internal/player"
)

// hitZone is a clickable/hoverable rectangular region in terminal cell
// coordinates (relative to Model's top-left corner).
type hitZone struct {
	id         string
	x, y, w, h int
	data       int
}

func (z hitZone) contains(x, y int) bool {
	return x >= z.x && x < z.x+z.w && y >= z.y && y < z.y+z.h
}

// mouseState tracks pointer hover, active press feedback, drags, and the
// hitZones registered during the latest renderMain().
type mouseState struct {
	hoverID  string
	pressID  string
	pressAt  time.Time
	hoverX   int
	hoverY   int
	dragging string // "seek" or "vol" while left mouse button is held
	zones    []hitZone
	overlay  fxRect
}

const mousePressFlash = 160 * time.Millisecond

func (m *Model) clearZones() {
	m.mouse.zones = m.mouse.zones[:0]
	m.mouse.overlay = fxRect{}
}

func (m *Model) addZone(id string, x, y, w, h int, data ...int) {
	if w <= 0 || h <= 0 {
		return
	}
	d := 0
	if len(data) > 0 {
		d = data[0]
	}
	m.mouse.zones = append(m.mouse.zones, hitZone{id: id, x: x, y: y, w: w, h: h, data: d})
}

func (m *Model) zoneAt(x, y int) (hitZone, bool) {
	// Picture lyrics move independently of cell layout. Test the latest painted frame.
	if l := m.lines; m.touchMode && l != nil && l.lyrWant && l.cellH > 0 && m.lyricsVisible() && !m.coverPanelFramed() && !m.mouse.overlay.contains(x, y) && x >= l.lyrCol && x < l.lyrCol+l.lyrCols && y >= l.lyrRow && y < l.lyrRow+l.lyrRows {
		py := (y-l.lyrRow)*l.cellH + l.cellH/2
		for _, item := range l.lyr.lastItems {
			if item.key >= 0 && py >= item.y && py < item.y+item.h {
				return hitZone{id: "lyric:line", data: item.key}, true
			}
		}
	}
	// Reverse order so overlays/more-specific zones registered later win.
	for _, zone := range slices.Backward(m.mouse.zones) {
		if zone.contains(x, y) {
			return zone, true
		}
	}
	return hitZone{}, false
}

func (m *Model) isHovered(id string) bool {
	return m.mouse.hoverID == id
}

func (m *Model) isPressed(id string) bool {
	return m.mouse.pressID == id && time.Since(m.mouse.pressAt) < mousePressFlash
}

func (m *Model) syncLinesHover() {
	if m.lines == nil {
		return
	}
	idx := -1
	switch m.mouse.hoverID {
	case "ctl:repeat":
		idx = 0
	case "ctl:shuffle":
		idx = 1
	case "ctl:play":
		idx = 2
	case "ctl:fav":
		idx = 3
	}
	m.lines.ctlHover = idx
}

func (m *Model) handleMouseMotion(msg tea.MouseMotionMsg) tea.Cmd {
	m.viewReuse = false
	m.mouse.hoverX, m.mouse.hoverY = msg.X, msg.Y
	// If dragging seek or volume, update continuously.
	if m.mouse.dragging != "" {
		for _, z := range m.mouse.zones {
			if z.id == m.mouse.dragging {
				return m.applyBarDrag(z, msg.X)
			}
		}
	}
	if z, ok := m.zoneAt(msg.X, msg.Y); ok {
		m.mouse.hoverID = z.id
		if m.touchMoreOpen && z.id != "touchmore:item" {
			return nil
		}
		switch z.id {
		case "tv:action":
			if m.tvMode && m.tvMenuOpen && m.activePanel < 0 && m.mode == modeNormal && m.songMenu == nil && m.prompt == nil {
				m.tvCursor = z.data
			}
		case "queue:item":
			m.queueMiniHover = true
			m.queueMiniCursor = z.data
		case "search:row":
			if m.mode == modeSearch {
				m.search.HoverRow(z.data)
			}
		case "songmenu:item":
			if m.songMenu != nil && z.data >= 0 && z.data < len(m.songMenu.items) {
				m.songMenu.idx = z.data
			}
		case "touchmore:item":
			if m.touchMoreOpen && z.data >= 0 {
				m.touchMoreIdx = z.data
			}
		case "panel:row":
			m.hoverPanelRow(z.data)
		}
	} else {
		m.mouse.hoverID = ""
	}
	m.syncLinesHover()
	return nil
}

func (m *Model) hoverPanelRow(row int) {
	if row < 0 || m.activePanel < 0 {
		return
	}
	switch m.panels[m.activePanel] {
	case m.settingsP:
		m.settingsP.m.HoverRow(row)
	case m.library:
		m.library.m.HoverRow(row)
	case m.feedP:
		m.feedP.m.HoverRow(row)
	case m.queue:
		if row < len(m.queueTracks) {
			m.queue.Select(row)
		}
	}
}

func (m *Model) handleMouseRelease(msg tea.MouseReleaseMsg) tea.Cmd {
	m.viewReuse = false
	if msg.Button == tea.MouseLeft {
		m.mouse.dragging = ""
	}
	return nil
}

func (m *Model) handleMouseClick(msg tea.MouseClickMsg) tea.Cmd {
	m.viewReuse = false
	if msg.Button != tea.MouseLeft {
		return nil
	}
	m.mouse.hoverX, m.mouse.hoverY = msg.X, msg.Y
	z, ok := m.zoneAt(msg.X, msg.Y)

	// Touch navigation bar buttons always remain accessible, even over overlays.
	if ok && strings.HasPrefix(z.id, "touch:") {
		m.mouse.hoverID = z.id
		m.mouse.pressID = z.id
		m.mouse.pressAt = time.Now()
		return m.handleTouchBtn(z.id)
	}

	if m.vizOpen() {
		return m.closeVisualizer()
	}

	if m.songMenu != nil {
		if ok && z.id == "songmenu:item" && z.data >= 0 && z.data < len(m.songMenu.items) {
			m.songMenu.idx = z.data
			return m.runSongMenuItem(m.songMenu.items[z.data])
		}
		if (ok && z.id == "songmenu:close") || !m.mouse.overlay.contains(msg.X, msg.Y) {
			m.songMenu = nil
		}
		return nil
	}

	if m.touchMoreOpen {
		if ok && (z.id == "touchmore:next" || z.id == "touchmore:prev") {
			m.touchMoreIdx = z.data
			return nil
		}
		if ok && z.id == "touchmore:item" {
			return m.execTouchMore(z.data)
		}
		if (ok && z.id == "touchmore:close") || !m.mouse.overlay.contains(msg.X, msg.Y) {
			m.touchMoreOpen = false
		}
		return nil
	}

	if m.prompt != nil && ok {
		switch z.id {
		case "prompt:cancel":
			return m.handlePromptKey("esc", tea.KeyPressMsg{})
		case "prompt:save":
			return m.handlePromptKey("enter", tea.KeyPressMsg{})
		}
	}
	if m.linkOffer != nil && ok {
		switch z.id {
		case "link:item":
			m.linkOffer.idx = z.data
			return m.handleLinkOfferKey("enter")
		case "link:close":
			return m.handleLinkOfferKey("esc")
		}
	}
	if m.mode == modePlaylistPicker && ok {
		switch z.id {
		case "playlist:item":
			m.playlistPickerCursor = z.data
			return m.handlePlaylistPickerKey("enter")
		case "playlist:up":
			return m.handlePlaylistPickerKey("up")
		case "playlist:down":
			return m.handlePlaylistPickerKey("down")
		case "playlist:close":
			return m.handlePlaylistPickerKey("esc")
		}
	}
	if m.prompt != nil || m.linkOffer != nil || m.mode == modePlaylistPicker {
		if !m.mouse.overlay.contains(msg.X, msg.Y) {
			m.prompt = nil
			m.linkOffer = nil
			if m.mode == modePlaylistPicker {
				m.mode = m.playlistPickerReturnMode
			}
		}
		return nil
	}

	if !ok {
		return nil
	}
	m.mouse.hoverID = z.id
	m.mouse.pressID = z.id
	m.mouse.pressAt = time.Now()
	m.syncLinesHover()

	switch z.id {
	case "cmd:item":
		suggestions := m.commandSuggestions()
		if z.data >= 0 && z.data < len(suggestions) {
			c := suggestions[z.data]
			m.cmdBuf = c.trigger
			if c.usage != c.trigger {
				m.cmdBuf += " "
			}
			m.cmdSuggIdx = 0
		}
		return nil
	case "cmd:clear":
		return m.handleCommandKey("ctrl+u")
	case "cmd:page":
		m.cmdSuggIdx = z.data
		return nil
	case "lang:page":
		m.lyricsP.m.PageLanguages(z.data)
		return nil
	case "lyric:line":
		return m.lyricsP.m.SeekLine(z.data)
	case "ctl:repeat", "ctl:shuffle", "ctl:prev", "ctl:play", "ctl:next", "ctl:fav":
		cmd, _ := m.playbackKey(map[string]string{"ctl:repeat": "r", "ctl:shuffle": "s", "ctl:prev": "p", "ctl:play": "space", "ctl:next": "n", "ctl:fav": "f"}[z.id])
		return cmd
	case "seek":
		m.mouse.dragging = "seek"
		return m.applyBarDrag(z, msg.X)
	case "vol":
		m.mouse.dragging = "vol"
		return m.applyBarDrag(z, msg.X)
	case "vol:mute":
		return m.executeCommand("mute")
	case "tv:action":
		m.tvCursor = z.data
		return m.execTVAction(z.data)
	case "queue:edit":
		m.queueMiniCursor = z.data
		m.queueMiniHover = true
		return nil
	case "queue:item":
		idx := z.data
		if idx >= 0 && idx < len(m.queueTracks) {
			activate := m.touchMode || m.queueMiniCursor == idx
			m.queueMiniCursor = idx
			if activate {
				return m.playQueueFrom(idx)
			}
		}
		return nil
	case "search:row":
		if m.mode == modeSearch && m.search.ClickRow(z.data) {
			return m.handleSearchKey("enter", tea.KeyPressMsg{Code: tea.KeyEnter})
		}
		return nil
	case "panel:row":
		return m.clickPanelRow(z.data, msg.X-z.x)
	case "hint:key":
		return m.clickHint(z.data)
	}
	return nil
}

func (m *Model) triggerKey(k string) tea.Cmd {
	m.linesTouchKey(k)
	if k == "space" {
		return m.handleKey(tea.KeyPressMsg{Code: tea.KeySpace})
	}
	if len([]rune(k)) == 1 {
		r := []rune(k)[0]
		return m.handleKey(tea.KeyPressMsg{Code: r, Text: k})
	}
	return nil
}

func (m *Model) applyBarDrag(z hitZone, x int) tea.Cmd {
	if z.w <= 1 {
		return nil
	}
	frac := float64(x-z.x) / float64(z.w-1)
	if frac < 0 {
		frac = 0
	} else if frac > 1 {
		frac = 1
	}
	switch z.id {
	case "seek":
		t := m.playerState.Track
		if t == nil || t.Duration <= 0 {
			return nil
		}
		target := time.Duration(math.Round(frac * float64(t.Duration)))
		if m.lines != nil {
			dir := 1.0
			if target < m.smoothPosition() {
				dir = -1.0
			}
			m.lines.touch(touchSeek, dir)
		}
		m.playerState.Position = target
		m.stateAt = time.Now()
		return m.playerCmd(func(p player.Player) error { return p.Seek(target) })
	case "vol":
		m.preMuteVol = -1
		m.playerState.Volume = frac
		return tea.Batch(
			m.playerCmd(func(p player.Player) error { return p.SetVolume(frac) }),
			func() tea.Msg { return saveVolumeMsg{vol: frac} },
		)
	}
	return nil
}

func (m *Model) clickPanelRow(row, x int) tea.Cmd {
	if row < 0 {
		return nil
	}
	// Mini-queue fallback follows the same header height as the list.
	if m.activePanel < 0 && m.mode == modeNormal && !m.debugView && (!m.tvMode || m.tvModeQueue) {
		header := queueHeaderRows(m.panelHeight())
		if row < header {
			return nil
		}
		idx := m.queueMiniOffset + row - header
		if idx >= 0 && idx < len(m.queueTracks) {
			activate := m.touchMode || m.queueMiniCursor == idx
			m.queueMiniCursor = idx
			if activate {
				return m.playQueueFrom(idx)
			}
			return nil
		}
		return nil
	}
	if m.activePanel < 0 {
		return nil
	}
	switch m.panels[m.activePanel] {
	case m.lyricsP:
		return m.lyricsP.m.PickRow(row)
	case m.historyP:
		if m.historyP.m.TouchSelect(row) {
			return m.handleNormalKey(tea.KeyPressMsg{Code: tea.KeyEnter}, "enter")
		}
	case m.eqP:
		return m.eqP.m.TouchGain(x, row)
	case m.settingsP:
		if m.touchMode {
			m.settingsP.m.HoverRow(row)
		}
		return m.settingsP.m.ClickRow(row)
	case m.library:
		if m.library.m.ClickRow(row) {
			return m.handleNormalKey(tea.KeyPressMsg{Code: tea.KeyEnter}, "enter")
		}
	case m.feedP:
		if m.feedP.m.ClickRow(row) {
			return m.handleNormalKey(tea.KeyPressMsg{Code: tea.KeyEnter}, "enter")
		}
	case m.queue:
		cur, _ := m.queue.SelectedTrack()
		if row < len(m.queueTracks) {
			if cur == row {
				return m.playQueueFrom(row)
			}
			m.queue.Select(row)
		}
	}
	return nil
}

func (m *Model) clickHint(idx int) tea.Cmd {
	switch idx {
	case 0:
		return m.triggerKey("space")
	case 1:
		return m.triggerKey("n")
	case 2:
		return m.triggerKey("p")
	case 3:
		return m.triggerKey("/")
	case 4:
		return m.triggerKey("l")
	case 5:
		return m.triggerKey("y")
	case 6:
		return m.triggerKey("v")
	case 7:
		return m.triggerKey(",")
	}
	return nil
}

// scanZones inspects the rendered screen (before linesPlace empties control
// marks) and registers exact hitZones for pixel controls, text controls,
// progress bars, and volume bars across every layout (boxed, cover, narrow).
func (m *Model) scanZones(content string) {
	rows := strings.Split(content, "\n")
	x0, x1, y0, y1 := 0, m.width, 1, m.nowPlayingHeight()+1
	if m.width == 0 || m.height == 0 {
		x1, y0, y1 = ansi.StringWidth(content), 0, len(rows)
	} else if m.coverView {
		f := m.coverFrame(len(m.coverStatusLines()))
		switch {
		case f.left == 0:
			y0, y1 = f.songY, f.songY+f.songH
		case m.coverPlain && !m.coverPanelFramed():
			x0, y0, y1 = f.left+1, f.top, f.top+f.panelH
		default:
			x1, y0, y1 = f.left, f.top, f.top+f.panelH
		}
	}
	seenSeek := false
	for y := y0; y < min(y1, len(rows)); y++ {
		raw := rows[y]
		if !strings.ContainsAny(raw, "⇄━─╸") && !strings.ContainsRune(raw, linesCtlMark) {
			continue
		}
		plain := ansi.Cut(ansi.Strip(raw), x0, x1)
		if plain == "" {
			continue
		}
		// 1. Pixel controls mark (4 buttons across linesCtlCols=24, 3 rows tall).
		if idx := strings.IndexRune(plain, linesCtlMark); idx >= 0 {
			col := utf8.RuneCountInString(plain[:idx])
			sliceW := linesCtlCols / 4
			ctlIDs := [4]string{"ctl:repeat", "ctl:shuffle", "ctl:play", "ctl:fav"}
			for i, id := range ctlIDs {
				m.addZone(id, x0+col+i*sliceW, max(0, y-1), sliceW, 3)
			}
		}
		// 2. Text controls (↺/↻, ⇄, ⏮, ▶/⏸, ⏭, ♡/♥).
		if strings.ContainsRune(plain, '⇄') {
			col := 0
			for _, r := range plain {
				switch r {
				case '↺', '↻':
					m.addZone("ctl:repeat", x0+max(0, col-1), y, 3, 1)
				case '⇄':
					m.addZone("ctl:shuffle", x0+max(0, col-1), y, 3, 1)
				case '⏮':
					m.addZone("ctl:prev", x0+max(0, col-1), y, 3, 1)
				case '▶', '⏸':
					m.addZone("ctl:play", x0+max(0, col-1), y, 3, 1)
				case '⏭':
					m.addZone("ctl:next", x0+max(0, col-1), y, 3, 1)
				case '♡', '♥':
					m.addZone("ctl:fav", x0+max(0, col-1), y, 3, 1)
				}
				col++
			}
		}
		// 3. Progress bar or volume bar (runs of ━ / ─ / ╸).
		// Note: when Kitty/pixel graphics draw labels (time / speaker / %),
		// the text cells for ♪ and % are blanked out; use !hasTime && seenSeek
		// to reliably tell the volume slider below apart from the seek slider.
		if strings.ContainsAny(plain, "━─╸") {
			isVol := strings.ContainsRune(plain, '%') || strings.ContainsRune(plain, '♪') || strings.ContainsRune(plain, '🔇')
			hasTime := strings.ContainsRune(plain, ':')
			isBoxBorder := strings.ContainsAny(plain, "╭╮╰╯")
			if !isBoxBorder {
				runes := []rune(plain)
				for i := 0; i < len(runes); i++ {
					if runes[i] == '━' || runes[i] == '─' || runes[i] == '╸' {
						start := i
						for i < len(runes) && (runes[i] == '━' || runes[i] == '─' || runes[i] == '╸') {
							i++
						}
						w := i - start
						if w >= 6 && (hasTime || isVol || strings.ContainsAny(plain, "━╸") || seenSeek) {
							id := "seek"
							if isVol || (!hasTime && seenSeek) {
								id = "vol"
							} else {
								seenSeek = true
							}
							m.addZone(id, x0+start, y, w, 1)
						}
					}
				}
			}
		}
	}
}
