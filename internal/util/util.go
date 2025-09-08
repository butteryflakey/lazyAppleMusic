package util

import (
	"encoding/json"
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
)

func JsonMarshalWhatever(v any) string {
	data, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	return string(data)
}

func ToTeaCmd[T tea.Msg](f func() T) tea.Cmd {
	return func() tea.Msg {
		return f()
	}
}

func ToTeaCmdMsg[T tea.Msg](msg T) tea.Cmd {
	return func() tea.Msg {
		return msg
	}
}

// FormatClock formats seconds as mm:ss (or hh:mm:ss when >= 1 hour)
func FormatClock(seconds int) string {
	if seconds < 0 {
		seconds = 0
	}
	h := seconds / 3600
	m := (seconds % 3600) / 60
	s := seconds % 60
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%d:%02d", m, s)
}
