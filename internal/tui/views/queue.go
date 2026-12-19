package views

import (
	"fmt"
	"strings"

	"github.com/tphx37/utuimp/internal/i18n"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/tphx37/utuimp/internal/provider"
	"github.com/tphx37/utuimp/internal/tui/styles"
)

type queueItem struct {
	track provider.Track
	pos   int
}

func (q queueItem) Title() string {
	return fmt.Sprintf("%d. %s", q.pos, q.track.Title)
}
func (q queueItem) Description() string {
	return fmt.Sprintf("   %s — %s", q.track.Artist, q.track.Album)
}
func (q queueItem) FilterValue() string { return q.track.Title }

type QueueModel struct {
	list      list.Model
	tracks    []provider.Track
	emptyText string
}

func NewQueue() *QueueModel {
	delegate := list.NewDefaultDelegate()
	delegate.Styles.SelectedTitle = delegate.Styles.SelectedTitle.Foreground(styles.ColorPrimary)
	delegate.Styles.SelectedDesc = delegate.Styles.SelectedDesc.Foreground(styles.ColorSubtle)

	l := list.New(nil, delegate, 0, 0)
	l.Title = i18n.T("Queue")
	l.Styles.Title = lipgloss.NewStyle().Foreground(styles.ColorPrimary).Bold(true)
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(false)

	return &QueueModel{list: l, emptyText: i18n.T("Queue is empty. Browse library or search to add tracks.")}
}

// NewHistory returns a track list titled "History" for recently played songs.
func NewHistory() *QueueModel {
	m := NewQueue()
	m.list.Title = i18n.T("History")
	m.emptyText = i18n.T("Nothing played yet.")
	return m
}

func (m *QueueModel) SetTracks(tracks []provider.Track) {
	m.tracks = tracks
	items := make([]list.Item, len(tracks))
	for i, t := range tracks {
		items[i] = queueItem{track: t, pos: i + 1}
	}
	m.list.SetItems(items)
}

func (m *QueueModel) Tracks() []provider.Track { return m.tracks }

// SelectedTrack returns the index and track of the currently highlighted queue
// item, or (-1, nil) if the queue is empty.
func (m *QueueModel) SelectedTrack() (int, *provider.Track) {
	idx := m.list.Index()
	if idx < 0 || idx >= len(m.tracks) {
		return -1, nil
	}
	t := m.tracks[idx]
	return idx, &t
}

func (m *QueueModel) SetSize(w, h int) {
	m.list.SetSize(w, h)
}

func (m *QueueModel) Select(idx int) {
	m.list.Select(idx)
}

func (m *QueueModel) Update(msg tea.KeyPressMsg) {
	m.list, _ = m.list.Update(msg)
}

func (m *QueueModel) View() string {
	if len(m.tracks) == 0 {
		return "\n" + centerLine(
			styles.QueueItemMuted.Render(m.emptyText),
			m.list.Width(),
		)
	}
	if styles.TouchUI {
		w := max(1, m.list.Width())
		start := m.touchStart()
		rows := []string{styles.Header.Render(m.list.Title), styles.QueueItemMuted.Render(strings.Repeat("─", w))}
		for i := start; i < min(len(m.tracks), start+max(1, m.list.Height()-2)); i++ {
			t := m.tracks[i]
			rows = append(rows, styles.TouchRow(ansi.Truncate(fmt.Sprintf(" %d   %s · %s", i+1, t.Title, t.Artist), w, "…"), w, i == m.list.Index(), false, false))
		}
		return strings.Join(rows, "\n")
	}
	return m.list.View()
}

func queueTrackLine(t provider.Track, idx, selected int) string {
	num := styles.QueueItemMuted.Render(fmt.Sprintf(i18n.T("%3d. "), idx+1))
	title := t.Title
	if idx == selected {
		title = styles.Selected.Render(title)
	} else {
		title = styles.QueueItem.Render(title)
	}
	artist := styles.QueueItemMuted.Render(" — " + t.Artist)
	return strings.TrimRight(num+title+artist, " ")
}

var _ = queueTrackLine // used as reference; list.Model handles rendering

func (m *QueueModel) touchStart() int {
	count := max(1, m.list.Height()-2)
	return min(max(0, m.list.Index()-count/2), max(0, len(m.tracks)-count))
}

func (m *QueueModel) TouchSelect(y int) bool {
	idx := m.touchStart() + y - 2
	if y < 2 || idx >= len(m.tracks) {
		return false
	}
	m.Select(idx)
	return true
}
