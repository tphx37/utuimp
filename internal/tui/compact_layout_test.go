package tui

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/tphx37/utuimp/internal/provider"
)

func TestCompactPanelsFitAndKeepQueueSelectionVisible(t *testing.T) {
	for _, size := range [][2]int{{32, 11}, {42, 16}, {78, 20}, {89, 26}, {94, 15}} {
		for _, cover := range []bool{false, true} {
			for _, mode := range []string{"keyboard", "touch", "tv"} {
				t.Run(fmt.Sprintf("%dx%d/cover=%t/%s", size[0], size[1], cover, mode), func(t *testing.T) {
					m := coverModel(t, 120, 35)
					m.coverView, m.coverPlain = cover, true
					m.coverQueueOpen = cover
					m.tvMode, m.touchMode = mode == "tv", mode == "touch"
					m.tvModeQueue = m.tvMode
					m.activePanel = -1
					m.width, m.height = size[0], size[1]
					for i := 3; i <= 23; i++ {
						m.queueTracks = append(m.queueTracks, provider.Track{ID: fmt.Sprint(i), Title: fmt.Sprintf("Queue track %02d", i)})
					}
					m.queue.SetTracks(m.queueTracks)
					m.queueMiniCursor = len(m.queueTracks) - 1
					render := func(want string) []string {
						t.Helper()
						content := ansi.Strip(m.renderMain())
						rows := strings.Split(content, "\n")
						if len(rows) != m.height || !strings.Contains(content, want) {
							t.Fatalf("want %q in %d rows, got:\n%s", want, m.height, content)
						}
						for _, row := range rows {
							if ansi.StringWidth(row) > m.width {
								t.Fatalf("row wraps past %d columns: %q", m.width, row)
							}
						}
						return rows
					}
					rows := render("Queue track 23")
					for _, zone := range m.mouse.zones {
						if zone.id == "queue:item" && zone.data == m.queueMiniCursor {
							if zone.y >= len(rows) || !strings.Contains(rows[zone.y], "Queue track 23") {
								t.Fatalf("the queue hit zone points to the wrong row: %+v", zone)
							}
						}
					}
					m.moveQueueMiniCursor(-1)
					render("Queue track 22")

					m.mode = modeSearch
					m.searchQuery = "needle"
					m.search.SetState([]provider.Track{{Title: "Matching track"}}, false, nil)
					render("Matching track")

					m.mode = modeCommand
					m.cmdSuggIdx = 20
					suggestions := m.commandSuggestions()
					m.cmdSuggIdx = min(m.cmdSuggIdx, len(suggestions)-1)
					if mode != "touch" {
						render(strings.Fields(suggestions[m.cmdSuggIdx].usage)[0])
					}

					m.mode = modeNormal
					for i, panel := range m.panels {
						if panel == m.settingsP {
							m.activePanel = i
							break
						}
					}
					m.settingsP.m.Open("integrations")
					render("Discord status")
				})
			}
		}
	}
}

func TestNarrowCoverKeepsLyricsAndPlayerVisible(t *testing.T) {
	m := coverModel(t, 52, 18)
	m.toggleCoverView()
	m.hintsHidden = true
	content := ansi.Strip(m.renderMain())
	lyric, title := strings.Index(content, "second line"), strings.Index(content, "Night Song")
	if lyric < 0 || title < 0 || lyric > title {
		t.Fatalf("wanted lyrics above the compact player:\n%s", content)
	}
	m.handleKey(tea.KeyPressMsg{Code: 'q', Text: "q"})
	if content = ansi.Strip(m.renderMain()); !strings.Contains(content, "Next One") {
		t.Fatalf("opening the queue hid its tracks:\n%s", content)
	}
}

func TestNarrowTabBarIncludesEveryService(t *testing.T) {
	var services []*Service
	for i, name := range []string{"Yandex Music", "Spotify", "YouTube Music", "SoundCloud", "Radio", "Local"} {
		services = append(services, &Service{Name: name, Hotkey: fmt.Sprint(i + 1)})
	}
	app := NewApp(services, len(services)-1)
	app.width = 32
	bar := app.tabBar()
	if ansi.StringWidth(bar) != app.width || len(app.tabRects) != len(services) {
		t.Fatalf("tabs exceed their width or were lost: %q, %v", bar, app.tabRects)
	}
	for i, zone := range app.tabRects {
		if zone.x+zone.w > app.width || app.tabAt(zone.x) != i {
			t.Fatalf("tab %d has an invalid hit zone: %+v", i, zone)
		}
	}
}

func TestShortModalKeepsSelectedActionsOnScreen(t *testing.T) {
	m := coverModel(t, 35, 13)
	m.coverView, m.touchMode = true, true
	m.songMenu = &songMenuState{track: *m.playerState.Track, idx: 11}
	for i := range 12 {
		m.songMenu.items = append(m.songMenu.items, songMenuItem{label: fmt.Sprintf("Action %02d", i)})
	}
	assertAction := func(id string, index int, label string) {
		t.Helper()
		content := ansi.Strip(m.renderMain())
		rows := strings.Split(content, "\n")
		if len(rows) != m.height || !strings.Contains(content, label) {
			t.Fatalf("focused action %q is missing or the modal is too tall:\n%s", label, content)
		}
		for _, zone := range m.mouse.zones {
			if zone.id == id && zone.data == index {
				if zone.y < len(rows) && strings.Contains(rows[zone.y], label) {
					return
				}
				break
			}
		}
		t.Fatalf("no matching touch target for %q", label)
	}
	assertAction("songmenu:item", 11, "Action 11")

	m.songMenu = nil
	m.mode = modePlaylistPicker
	for i := range 15 {
		m.playlistPickerItems = append(m.playlistPickerItems, provider.Playlist{Name: fmt.Sprintf("List %02d", i)})
	}
	m.playlistPickerCursor = 14
	assertAction("playlist:item", 14, "List 14")
}
