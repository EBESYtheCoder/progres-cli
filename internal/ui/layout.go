package ui

import (
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// Column describes one table column. Widths count terminal cells.
type Column struct {
	Header string
	Width  int
	Right  bool
}

// panelWidth is the fixed width of the main panels. It leaves a small margin
// on both sides and stays readable on very wide terminals.
func (m Model) panelWidth() int {
	w := m.width - 4
	if w < 64 {
		w = 64
	}
	if w > 108 {
		w = 108
	}
	return w
}

// visibleHeight is the number of body lines that fit under the panel header.
func (m Model) visibleHeight() int {
	h := m.height - 11
	if h < 4 {
		h = 4
	}
	return h
}

func stylePanel(width int) lipgloss.Style {
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colorBorder).
		Padding(1, 2).
		Width(width)
}

func keyHint(key, desc string) string {
	return styleAccent.Render(key) + " " + styleMuted.Render(desc)
}

func helpBar(parts ...string) string {
	separator := styleMuted.Render("  ·  ")
	return strings.Join(parts, separator)
}

func divider(width int) string {
	if width < 1 {
		width = 1
	}
	return lipgloss.NewStyle().Foreground(colorBorder).Render(strings.Repeat("─", width))
}

// truncate shortens s to n cells, ending with an ellipsis when cut.
func truncate(s string, n int) string {
	if n <= 0 {
		return ""
	}
	if ansi.StringWidth(s) <= n {
		return s
	}
	if n <= 1 {
		return ansi.Truncate(s, n, "")
	}
	return ansi.Truncate(s, n, "…")
}

// fitWidth truncates or pads s to exactly width cells.
func fitWidth(s string, width int, right bool) string {
	if width <= 0 {
		return ""
	}
	if ansi.StringWidth(s) > width {
		if width <= 1 {
			s = ansi.Truncate(s, width, "")
		} else {
			s = ansi.Truncate(s, width-1, "…")
		}
	}
	pad := width - ansi.StringWidth(s)
	if pad < 0 {
		pad = 0
	}
	if right {
		return strings.Repeat(" ", pad) + s
	}
	return s + strings.Repeat(" ", pad)
}

// wrapText wraps plain text to width cells, keeping existing newlines.
func wrapText(s string, width int) string {
	if width < 1 {
		return s
	}
	var out []string
	for _, paragraph := range strings.Split(s, "\n") {
		words := strings.Fields(paragraph)
		if len(words) == 0 {
			out = append(out, "")
			continue
		}
		line := ""
		for _, word := range words {
			candidate := word
			if line != "" {
				candidate = line + " " + word
			}
			if ansi.StringWidth(candidate) <= width {
				line = candidate
				continue
			}
			if line != "" {
				out = append(out, line)
			}
			for ansi.StringWidth(word) > width {
				cut := ansi.Truncate(word, width, "")
				out = append(out, cut)
				word = strings.TrimPrefix(word, cut)
			}
			line = word
		}
		if line != "" {
			out = append(out, line)
		}
	}
	return strings.Join(out, "\n")
}

// RenderTable draws a simple aligned table. styleCell may be nil, in which
// case every cell uses the default foreground style.
func RenderTable(cols []Column, rows [][]string, styleCell func(row, col int, text string) lipgloss.Style) string {
	headerStyle := lipgloss.NewStyle().Foreground(colorAccent).Bold(true)
	lineStyle := lipgloss.NewStyle().Foreground(colorBorder)
	sep := lineStyle.Render("  ")

	var out strings.Builder
	for i, col := range cols {
		if i > 0 {
			out.WriteString(sep)
		}
		out.WriteString(headerStyle.Render(fitWidth(col.Header, col.Width, col.Right)))
	}
	out.WriteString("\n")
	for i, col := range cols {
		if i > 0 {
			out.WriteString(sep)
		}
		out.WriteString(lineStyle.Render(strings.Repeat("─", col.Width)))
	}
	out.WriteString("\n")

	for r, row := range rows {
		for c, col := range cols {
			if c > 0 {
				out.WriteString(sep)
			}
			value := ""
			if c < len(row) {
				value = row[c]
			}
			style := styleFg
			if styleCell != nil {
				style = styleCell(r, c, value)
			}
			out.WriteString(style.Render(fitWidth(value, col.Width, col.Right)))
		}
		out.WriteString("\n")
	}
	return strings.TrimRight(out.String(), "\n")
}

func formatNum(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

func nonEmpty(parts ...string) []string {
	var out []string
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
