package tui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/tphx37/utuimp/internal/config"
	"github.com/tphx37/utuimp/internal/lyrics"
	"github.com/tphx37/utuimp/internal/provider"
	"github.com/tphx37/utuimp/internal/tui/views"
)

func TestMouseHoverAndClickControls(t *testing.T) {
	p := newMockPlayer()
	m := New(&config.Config{Graphics: "off"}, nil, p, Options{TouchMode: true})
	m.introStep = introDone
	m.noAnim = true
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	tr := provider.Track{ID: "1", Title: "Song", Artist: "Artist", Duration: 120 * time.Second}
	m.queueTracks = []provider.Track{tr}
	m.queueIDs = []string{"1"}
	m.playerState.Track = &tr
	m.playerState.Playing = false

	_ = m.View()

	var playZone hitZone
	found := false
	for _, z := range m.mouse.zones {
		if z.id == "ctl:play" {
			playZone = z
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected ctl:play hitZone to be registered")
	}

	m.Update(tea.MouseMotionMsg{X: playZone.x + 1, Y: playZone.y})
	if !m.isHovered("ctl:play") {
		t.Errorf("expected ctl:play to be hovered, got %q", m.mouse.hoverID)
	}

	_, cmd := m.Update(tea.MouseClickMsg{X: playZone.x + 1, Y: playZone.y, Button: tea.MouseLeft})
	if cmd != nil {
		_ = cmd()
	}
	if !m.isPressed("ctl:play") {
		t.Error("expected ctl:play press feedback to be active")
	}
	if !p.playCalled {
		t.Error("expected clicking ctl:play to call Play()")
	}
}

func TestNormalModeUnchangedNoTouchOrMouseClick(t *testing.T) {
	p := newMockPlayer()
	m := New(&config.Config{Graphics: "off"}, nil, p, Options{})
	m.introStep = introDone
	m.noAnim = true
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	tr := provider.Track{ID: "1", Title: "Song", Artist: "Artist", Duration: 120 * time.Second}
	m.playerState.Track = &tr
	v := m.View()
	if v.MouseMode != tea.MouseModeCellMotion {
		t.Errorf("expected normal mode MouseModeCellMotion, got %v", v.MouseMode)
	}
	if !strings.Contains(ansi.Strip(v.Content), "spc play/pause") {
		t.Errorf("expected normal keyboard hints in normal mode:\n%s", ansi.Strip(v.Content))
	}
	// Mouse click must NOT trigger playback in normal mode.
	for _, z := range m.mouse.zones {
		if z.id == "ctl:play" {
			m.Update(tea.MouseClickMsg{X: z.x + 1, Y: z.y, Button: tea.MouseLeft})
		}
	}
	if p.playCalled {
		t.Errorf("normal mode must not act on touch/mouse clicks")
	}
}

func TestScanZonesVolumeDistinctFromSeekWithoutPercentLabel(t *testing.T) {
	m := newModel(newMockPlayer())
	screen := strings.Join([]string{
		"  0:24  ━━━━━━━━──────────  2:43  ",
		"        ━━━━━━━━━━━━──────        ",
	}, "\n")
	m.scanZones(screen)

	var seekRows, volRows []int
	for _, z := range m.mouse.zones {
		switch z.id {
		case "seek":
			seekRows = append(seekRows, z.y)
		case "vol":
			volRows = append(volRows, z.y)
		}
	}
	if len(seekRows) != 1 || seekRows[0] != 0 {
		t.Fatalf("expected seek on row 0, got %v", seekRows)
	}
	if len(volRows) != 1 || volRows[0] != 1 {
		t.Fatalf("expected vol on row 1 even without %% label, got %v", volRows)
	}
}

func TestAppTabBarClickAndHover(t *testing.T) {
	m1 := New(&config.Config{Graphics: "off"}, nil, newMockPlayer(), Options{TouchMode: true})
	m2 := New(&config.Config{Graphics: "off"}, nil, newMockPlayer(), Options{TouchMode: true})
	s1 := &Service{Name: "Yandex", Key: "yandex", Model: m1}
	s2 := &Service{Name: "Radio", Key: "radio", Model: m2}
	a := NewApp([]*Service{s1, s2}, 0)
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	_ = a.View()

	if len(a.tabRects) < 2 {
		t.Fatalf("expected 2 tab rects, got %d", len(a.tabRects))
	}
	tab2 := a.tabRects[1]
	a.Update(tea.MouseMotionMsg{X: tab2.x + 1, Y: 0})
	if a.hoverTab != 1 {
		t.Errorf("expected hoverTab=1, got %d", a.hoverTab)
	}
	a.Update(tea.MouseClickMsg{X: tab2.x + 1, Y: 0, Button: tea.MouseLeft})
	if a.Active() != 1 {
		t.Errorf("expected active tab 1 after click, got %d", a.Active())
	}
}

func TestTVModeCoverViewLyricsAndActions(t *testing.T) {
	p := newMockPlayer()
	m := New(&config.Config{Graphics: "off"}, nil, p, Options{TVMode: true})
	m.introStep = introDone
	m.noAnim = true
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})

	// Idle screen in --tv mode must show remote menu hint, not keyboard shortcuts.
	idle := ansi.Strip(m.View().Content)
	if strings.Contains(idle, "l  library") || strings.Contains(idle, "/  search") {
		t.Errorf("TV idle screen must not show keyboard shortcuts:\n%s", idle)
	}
	if !strings.Contains(idle, "open menu") {
		t.Errorf("TV idle screen should show hint to open menu:\n%s", idle)
	}

	tr := provider.Track{ID: "1", Title: "Glass Harbor", Artist: "Lumen Drift", Duration: 163 * time.Second}
	m.playerState.Track = &tr
	m.lyricsP.m.SetLyrics(&lyrics.Result{Lines: []lyrics.Line{{Text: "every hull a little song"}}}, nil)
	m.lastLyricsTrackID = "1"
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})

	if !m.coverView {
		t.Fatal("expected --tv mode to be based on Cover View")
	}
	v := m.View()
	if !strings.Contains(v.Content, "every hull a little song") {
		t.Fatalf("expected Lyrics visible by default in --tv mode:\n%s", v.Content)
	}
	if strings.Contains(v.Content, "spc play/pause") {
		t.Errorf("TV mode should not show keyboard hints")
	}

	// Pressing Esc or Enter or Up/Down invokes TV Remote Actions from remote.
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if !m.tvMenuOpen {
		t.Fatal("expected Esc in --tv mode home to invoke TV Remote Actions")
	}
	v = m.View()
	if !strings.Contains(v.Content, "TV Remote Actions") {
		t.Fatalf("expected TV Remote Actions when invoked:\n%s", v.Content)
	}
	if !strings.Contains(v.Content, "Next Service") || !strings.Contains(v.Content, "Previous Service") {
		t.Errorf("expected separate Next Service and Previous Service items")
	}

	_, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd != nil {
		_ = cmd()
	}
	if !p.playCalled {
		t.Errorf("expected Enter on Play/Pause in TV mode to call Play()")
	}

	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.tvMenuOpen || !m.lyricsVisible() {
		t.Errorf("expected Esc to close TV Remote Actions and return to Lyrics (tvMenuOpen=%v, lyricsVisible=%v)", m.tvMenuOpen, m.lyricsVisible())
	}
}

func TestTouchModeLyricsToggleQueueAndCards(t *testing.T) {
	p := newMockPlayer()
	m := New(&config.Config{Graphics: "off"}, nil, p, Options{TouchMode: true})
	m.introStep = introDone
	m.noAnim = true
	m.queueTracks = []provider.Track{
		{ID: "1", Title: "Track One", Artist: "Artist A", Duration: 100 * time.Second},
		{ID: "2", Title: "Track Two", Artist: "Artist B", Duration: 120 * time.Second},
	}
	m.queue.SetTracks(m.queueTracks)
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})

	v := m.View()
	if strings.Contains(v.Content, "spc play/pause") {
		t.Errorf("touch mode should not show keyboard shortcut footer")
	}
	if !m.touchBtnActive("lyrics") || m.touchBtnActive("queue") {
		t.Errorf("expected lyrics active and queue inactive initially (lyrics=%v, queue=%v)",
			m.touchBtnActive("lyrics"), m.touchBtnActive("queue"))
	}

	findZone := func(id string, data int) (hitZone, bool) {
		for _, z := range m.mouse.zones {
			if z.id == id && (data < 0 || z.data == data) {
				return z, true
			}
		}
		return hitZone{}, false
	}

	qz, ok := findZone("touch:queue", -1)
	if !ok {
		t.Fatal("expected touch:queue hitZone")
	}
	m.Update(tea.MouseClickMsg{X: qz.x + 1, Y: qz.y, Button: tea.MouseLeft})
	_ = m.View()

	qItem, ok := findZone("queue:item", 1)
	if !ok {
		t.Fatal("expected queue:item hitZone for index 1")
	}
	// Hover moves selection automatically without clicking.
	m.Update(tea.MouseMotionMsg{X: qItem.x + 2, Y: qItem.y})
	if m.queueMiniCursor != 1 {
		t.Errorf("expected hovering Track Two card to move cursor to 1, got %d", m.queueMiniCursor)
	}
	m.Update(tea.MouseClickMsg{X: qItem.x + 2, Y: qItem.y, Button: tea.MouseLeft})
	if m.queueMiniCursor != 1 {
		t.Errorf("expected clicking Track Two card to keep cursor 1, got %d", m.queueMiniCursor)
	}

	// Prev/Next and More (…) touch buttons must be registered and functional.
	nextZ, ok := findZone("touch:next", -1)
	if !ok {
		t.Fatal("expected touch:next hitZone")
	}
	_, cmd := m.Update(tea.MouseClickMsg{X: nextZ.x, Y: nextZ.y, Button: tea.MouseLeft})
	if cmd != nil {
		_ = cmd()
	}
	moreZ, ok := findZone("touch:more", -1)
	if !ok {
		t.Fatal("expected touch:more hitZone")
	}
	m.Update(tea.MouseClickMsg{X: moreZ.x, Y: moreZ.y, Button: tea.MouseLeft})
	if !m.touchMoreOpen {
		t.Fatal("expected clicking … button to open touchMore menu")
	}
	vMore := ansi.Strip(m.View().Content)
	if !strings.Contains(vMore, "More actions") || !strings.Contains(vMore, "Equalizer") {
		t.Errorf("expected More actions menu in view:\n%s", vMore)
	}

	// Song menu (i) selected item text must remain visible and follow mouse hover.
	m.touchMoreOpen = false
	m.songMenu = &songMenuState{
		track: trOrZero(m.queueTracks),
		items: []songMenuItem{{label: "Open Album"}, {label: "Copy Link"}},
		idx:   0,
	}
	vSM := ansi.Strip(m.View().Content)
	if !strings.Contains(vSM, "Open Album") || !strings.Contains(vSM, "Copy Link") {
		t.Errorf("expected song menu items visible:\n%s", vSM)
	}
	if smZ, ok := findZone("songmenu:item", 1); ok {
		m.Update(tea.MouseMotionMsg{X: smZ.x + 1, Y: smZ.y})
		if m.songMenu.idx != 1 {
			t.Errorf("expected hovering songmenu item 1 to select idx=1, got %d", m.songMenu.idx)
		}
	} else {
		t.Fatal("expected songmenu:item hitZone for index 1")
	}
}

func trOrZero(ts []provider.Track) provider.Track {
	if len(ts) > 0 {
		return ts[0]
	}
	return provider.Track{Title: "Track"}
}

func TestVisualizerClosesOnPhysicalKeysAndClick(t *testing.T) {
	for _, key := range []tea.KeyPressMsg{
		{Code: tea.KeyEscape},
		{Code: 'q', Text: "q"},
		{Code: 'v', Text: "v"},
		{Code: 'V', Text: "V"},
	} {
		m := newModel(newMockPlayer())
		m.introStep = introDone
		m.noAnim = true
		m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
		m.openVisualizer()
		if !m.vizOpen() {
			t.Fatal("expected visualizer to open")
		}
		m.Update(key)
		if m.vizOpen() {
			t.Errorf("expected visualizer to close on key %q", key.String())
		}
	}
}

func TestTouchCompactNavigation(t *testing.T) {
	p := newMockPlayer()
	m := New(&config.Config{Graphics: "off"}, nil, p, Options{TouchMode: true})
	m.introStep = introDone
	m.noAnim = true
	for _, w := range []int{40, 60, 80, 120} {
		m.Update(tea.WindowSizeMsg{Width: w, Height: 24})
		_ = m.View()
		for _, id := range []string{"play", "next", "queue", "search", "more", "enter", "back", "library", "lyrics"} {
			found := false
			for _, z := range m.mouse.zones {
				if z.id == "touch:"+id && z.x >= 0 && z.x+z.w <= w && z.y < 24 {
					found = true
				}
			}
			if !found {
				t.Errorf("%d missing %s", w, id)
			}
		}
	}
	m.handleTouchBtn("touch:search")
	m.searchQuery = "jazz"
	if cmd := m.handleTouchBtn("touch:play"); cmd != nil {
		cmd()
	}
	if !p.playCalled || m.searchQuery != "jazz" || m.mode != modeSearch {
		t.Error("play interfered with search")
	}
	m.handleTouchBtn("touch:queue")
	m.handleTouchBtn("touch:lyrics")
	if !m.touchBtnActive("lyrics") || m.touchBtnActive("queue") {
		t.Error("wrong active tab")
	}
}

func TestTVGridFocus(t *testing.T) {
	m := New(&config.Config{Graphics: "off"}, nil, newMockPlayer(), Options{TVMode: true})
	m.introStep = introDone
	m.noAnim = true
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 26})
	m.handleTVKey("enter")
	m.handleTVKey("right")
	m.handleTVKey("down")
	if m.tvCursor != 3 {
		t.Fatal(m.tvCursor)
	}
	for range m.tvActions() {
		_ = m.View()
		found := false
		for _, z := range m.mouse.zones {
			if z.id == "tv:action" && z.data == m.tvCursor {
				found = true
			}
		}
		if !found {
			t.Fatalf("invisible selection %d", m.tvCursor)
		}
		m.handleTVKey("right")
	}
	m.handleTVKey("backspace")
	if m.tvMenuOpen {
		t.Fatal("back did not close the menu")
	}
}

func TestTouchLyricRowsAndPickers(t *testing.T) {
	for _, width := range []int{55, 120} {
		m := New(&config.Config{Graphics: "off"}, nil, newMockPlayer(), Options{TouchMode: true})
		m.introStep = introDone
		m.noAnim = true
		m.playerState.Track = &provider.Track{Title: "Track", ID: "test", Duration: time.Minute}
		m.lastLyricsTrackID = "test"
		m.lyricsP.m.SetLyrics(&lyrics.Result{Synced: true, Lines: []lyrics.Line{{Start: time.Second, Text: "First line"}, {Start: 5 * time.Second, Text: "Second line"}}}, nil)
		m.Update(tea.WindowSizeMsg{Width: width, Height: 30})
		click := func(id string, idx int) tea.Cmd {
			t.Helper()
			v := m.View()
			for _, z := range m.mouse.zones {
				if z.id == id && (idx < 0 || idx == z.data) && z.y < 30 {
					return m.handleMouseClick(tea.MouseClickMsg{Button: tea.MouseLeft, X: z.x + z.w/2, Y: z.y})
				}
			}
			t.Fatalf("no %s %d at width %d\n%s", id, idx, width, ansi.Strip(v.Content))
			return nil
		}
		cmd := click("lyric:line", 1)
		if cmd == nil || cmd().(views.LyricsSeekMsg).Position != 5*time.Second {
			t.Fatal("wrong seek")
		}
		more := func(id string) {
			t.Helper()
			click("touch:more", -1)
			for i, item := range m.touchMoreItems() {
				if item.id == id {
					click("touchmore:item", i)
					return
				}
			}
			t.Fatalf("missing %s", id)
		}
		more("language")
		if !m.lyricsP.m.PickerOpen() {
			t.Fatal("missing picker")
		}
		if c := click("panel:row", 4); c == nil || m.lyricsP.m.PickerOpen() {
			t.Fatal("language tap")
		}
		more("source")
		if c := click("panel:row", 5); c == nil || m.lyricsP.m.PickerOpen() {
			t.Fatal("source tap")
		}
	}
}

func TestTouchCommandsFillThenRun(t *testing.T) {
	m := New(&config.Config{Graphics: "off"}, nil, newMockPlayer(), Options{TouchMode: true})
	m.introStep = introDone
	m.noAnim = true
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 32})
	click := func(id string, idx int) {
		t.Helper()
		v := m.View()
		for _, z := range m.mouse.zones {
			if z.id == id && (idx < 0 || idx == z.data) {
				m.Update(tea.MouseClickMsg{X: z.x + z.w/2, Y: z.y, Button: tea.MouseLeft})
				return
			}
		}
		t.Fatalf("no %s %d\n%s", id, idx, ansi.Strip(v.Content))
	}
	if m.touchRows() != 2 || !strings.Contains(ansi.Strip(m.renderTouchBar(120, 30)), " i ") {
		t.Fatal("expected two rows and song info")
	}
	click("touch:more", -1)
	for i, b := range m.touchMoreItems() {
		if b.id == "command" {
			click("touchmore:item", i)
			break
		}
	}
	choose := func(name string) {
		t.Helper()
		for i, c := range m.commandSuggestions() {
			if c.trigger == name {
				click("cmd:item", i)
				return
			}
		}
		t.Fatal(name)
	}
	choose("quality")
	if m.cmdBuf != "quality " {
		t.Fatal(m.cmdBuf)
	}
	click("cmd:clear", -1)
	choose("vol")
	if m.cmdBuf != "vol " {
		t.Fatal(m.cmdBuf)
	}
	m.Update(tea.KeyPressMsg{Code: '4', Text: "4"})
	m.Update(tea.KeyPressMsg{Code: '2', Text: "2"})
	if !strings.Contains(ansi.Strip(m.View().Content), "vol 42") {
		t.Fatal("command line hidden")
	}
	click("cmd:clear", -1)
	choose("about")
	if m.mode != modeCommand || m.cmdBuf != "about" {
		t.Fatal("tap should only fill the buffer")
	}
	click("touch:enter", -1)
	if m.mode != modeNormal || m.activePanel < 0 || m.panels[m.activePanel] != m.aboutP {
		t.Fatal("OK did not run about")
	}
}
