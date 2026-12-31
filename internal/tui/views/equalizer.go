package views

import (
	"fmt"
	"math"
	"strings"

	"github.com/tphx37/utuimp/internal/i18n"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/tphx37/utuimp/internal/player"
	"github.com/tphx37/utuimp/internal/tui/styles"
)

const (
	eqMinGain = -12.0
	eqMaxGain = 12.0
	eqStep    = 0.5

	eqMaxBarH = 24
)

type EQChangeMsg struct {
	Bands []player.EQBand
}

type EQModel struct {
	bands  []player.EQBand
	cursor int
	width  int
	height int
}

func NewEqualizer(bands []player.EQBand) *EQModel {
	if len(bands) == 0 {
		bands = player.DefaultEQBands()
	}
	return &EQModel{bands: bands}
}

func (m *EQModel) SetSize(w, h int) { m.width = w; m.height = h }

func (m *EQModel) Bands() []player.EQBand { return m.bands }

func (m *EQModel) Cursor() int { return m.cursor }

func (m *EQModel) Update(msg tea.KeyPressMsg) tea.Cmd {
	switch msg.String() {
	case "left", "h":
		if m.cursor > 0 {
			m.cursor--
		}
	case "right", "l":
		if m.cursor < len(m.bands)-1 {
			m.cursor++
		}
	case "up", "k":
		b := &m.bands[m.cursor]
		b.Gain = math.Min(eqMaxGain, b.Gain+eqStep)
		return func() tea.Msg { return EQChangeMsg{Bands: m.bands} }
	case "down", "j":
		b := &m.bands[m.cursor]
		b.Gain = math.Max(eqMinGain, b.Gain-eqStep)
		return func() tea.Msg { return EQChangeMsg{Bands: m.bands} }
	case "0":
		m.bands[m.cursor].Gain = 0
		return func() tea.Msg { return EQChangeMsg{Bands: m.bands} }
	case "r":
		for i := range m.bands {
			m.bands[i].Gain = 0
		}
		return func() tea.Msg { return EQChangeMsg{Bands: m.bands} }
	}
	return nil
}

func (m *EQModel) bandWindow() (start, end, colW int) {
	const minColW = 7
	count := min(len(m.bands), max(1, (m.width-2)/minColW))
	start = m.cursor / count * count
	return start, min(start+count, len(m.bands)), max(minColW, (m.width-2)/count)
}

func (m *EQModel) chartHeaderRows() int {
	if m.height >= 10 {
		return 2
	}
	if m.height >= 6 {
		return 1
	}
	return 0
}

func (m *EQModel) barHeight() int {
	// Gain and frequency labels take two rows, and a bar includes zero.
	bar := m.height - m.chartHeaderRows() - 3
	if m.height >= 10 {
		bar-- // help line
	}
	return max(0, min(eqMaxBarH, bar))
}

func (m *EQModel) View() string {
	if len(m.bands) == 0 || m.height < 1 {
		return ""
	}
	title := lipgloss.NewStyle().
		Foreground(styles.ColorPrimary).
		Bold(true).
		Render(i18n.T("Equalizer"))
	help := styles.QueueItemMuted.Render(i18n.T("←/→ band  ↑/↓ gain  0 reset band  r reset all  e close"))
	if styles.TouchUI {
		help = styles.QueueItemMuted.Render(i18n.T("Tap a bar to set gain · Tap Hz to reset"))
	}
	start, end, colW := m.bandWindow()
	if start > 0 || end < len(m.bands) {
		title += styles.QueueItemMuted.Render(fmt.Sprintf("  %d–%d / %d", start+1, end, len(m.bands)))
	}
	barH := m.barHeight()
	var cols []string
	for i := start; i < end; i++ {
		cols = append(cols, m.renderBand(i, m.bands[i], colW, barH))
	}
	lines := []string{title, ""}[:m.chartHeaderRows()]
	lines = append(lines, lipgloss.JoinHorizontal(lipgloss.Top, cols...))
	if m.height >= 10 {
		lines = append(lines, help)
	}
	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}

func (m *EQModel) renderBand(idx int, b player.EQBand, colW, barH int) string {
	filled := int(math.Round((b.Gain - eqMinGain) / (eqMaxGain - eqMinGain) * float64(barH)))
	zeroLine := barH / 2

	selected := idx == m.cursor

	barColor := styles.ColorSubtle
	if b.Gain > 0 {
		barColor = styles.ColorActive
	} else if b.Gain < 0 {
		barColor = styles.ColorError
	}
	if selected {
		barColor = styles.ColorPrimary
	}

	var rows []string
	for row := barH; row >= 0; row-- {
		var ch string
		switch {
		case row == zeroLine:
			ch = "─"
		case row == filled:
			ch = "█"
		case (b.Gain > 0 && row <= filled && row > zeroLine) ||
			(b.Gain < 0 && row >= filled && row < zeroLine):
			ch = "│"
		default:
			ch = " "
		}
		rows = append(rows, lipgloss.NewStyle().Foreground(barColor).Render(ch))
	}

	bar := strings.Join(rows, "\n")

	freq := formatFreq(b.Frequency)
	gain := fmt.Sprintf("%+.1f", b.Gain)

	freqStyle := lipgloss.NewStyle().Width(colW).Align(lipgloss.Center).Foreground(styles.ColorMuted)
	gainStyle := lipgloss.NewStyle().Width(colW).Align(lipgloss.Center).Foreground(styles.ColorFg)
	if selected {
		freqStyle = freqStyle.Foreground(styles.ColorPrimary).Bold(true)
		gainStyle = gainStyle.Foreground(styles.ColorPrimary).Bold(true)
	}

	var col string
	switch {
	case m.height == 1:
		col = gainStyle.Render(freq + ":" + gain)
	case barH == 0:
		col = lipgloss.JoinVertical(lipgloss.Center, gainStyle.Render(gain), freqStyle.Render(freq))
	default:
		col = lipgloss.JoinVertical(lipgloss.Center, gainStyle.Render(gain), bar, freqStyle.Render(freq))
	}

	return lipgloss.NewStyle().Width(colW).Align(lipgloss.Center).Render(col)
}

func formatFreq(f float64) string {
	if f >= 1000 {
		return fmt.Sprintf("%.0fk", f/1000)
	}
	return fmt.Sprintf("%.0f", f)
}

func (m *EQModel) TouchGain(x, y int) tea.Cmd {
	if len(m.bands) == 0 || x < 0 {
		return nil
	}
	start, end, colW := m.bandWindow()
	col := start + x/colW
	gainRow := m.chartHeaderRows()
	h := m.barHeight()
	freqRow := gainRow + 1
	if h > 0 {
		freqRow += h + 1
	}
	if col >= end || y < gainRow || y > freqRow {
		return nil
	}
	m.cursor = col
	if y == freqRow {
		return m.Update(tea.KeyPressMsg{Code: '0', Text: "0"})
	}
	if y == gainRow {
		return nil
	}
	gain := eqMaxGain - float64(y-gainRow-1)*(eqMaxGain-eqMinGain)/float64(h)
	m.bands[col].Gain = math.Round(gain/eqStep) * eqStep
	bands := append([]player.EQBand(nil), m.bands...)
	return func() tea.Msg { return EQChangeMsg{Bands: bands} }
}
