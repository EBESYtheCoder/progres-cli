package ui

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"

	"github.com/ebesythecoder/progres-cli/internal/i18n"
	"github.com/ebesythecoder/progres-cli/internal/models"
)

type deadlineItem struct {
	grade     models.NoteExamen
	date      time.Time
	left      string
	leftStyle lipgloss.Style
}

func (m Model) deadlineItems() []deadlineItem {
	now := m.nowTime()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	var items []deadlineItem
	for _, g := range m.snap.Exams {
		raw := strings.TrimSpace(g.Deadline)
		if raw == "" {
			continue
		}
		date, err := time.ParseInLocation("2006-01-02", raw, now.Location())
		if err != nil {
			continue
		}
		days := int(date.Sub(today).Hours() / 24)
		left := fmt.Sprintf("%d %s", days, i18n.T("days left"))
		style := styleSuccess
		switch {
		case days < 0:
			left = i18n.T("Deadline passed")
			style = styleMuted
		case days == 0:
			left = i18n.T("Today")
			style = styleAccent2
		case days == 1:
			left = i18n.T("Tomorrow")
			style = styleAccent2
		case days <= 3:
			style = styleAccent2
		}
		items = append(items, deadlineItem{grade: g, date: date, left: left, leftStyle: style})
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].date.Before(items[j].date) })
	return items
}

func (m Model) deadlinesBody() string {
	items := m.deadlineItems()
	if len(items) == 0 {
		return styleMuted.Render(i18n.T("No appeal deadlines"))
	}
	cols := []Column{
		{Header: i18n.T("Deadline"), Width: 12},
		{Header: i18n.T("Subject"), Width: 34},
		{Header: i18n.T("Grade"), Width: 8, Right: true},
		{Header: i18n.T("Remaining"), Width: 16},
	}
	rows := make([][]string, 0, len(items))
	for _, it := range items {
		gradeText := "—"
		if it.grade.Grade != nil {
			gradeText = fmt.Sprintf("%.2f", *it.grade.Grade)
		}
		rows = append(rows, []string{
			it.date.Format("02/01/2006"),
			it.grade.Subject,
			gradeText,
			it.left,
		})
	}
	return RenderTable(cols, rows, func(r, c int, _ string) lipgloss.Style {
		switch c {
		case 2:
			if items[r].grade.Grade == nil {
				return styleMuted
			}
			return gradeStyle(*items[r].grade.Grade)
		case 3:
			return items[r].leftStyle
		default:
			return styleFg
		}
	})
}
