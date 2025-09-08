package tui

import (
	"io"
	"limiu82214/lazyAppleMusic/internal/bridge"
	"limiu82214/lazyAppleMusic/internal/constant"
	"limiu82214/lazyAppleMusic/internal/model"
	"limiu82214/lazyAppleMusic/internal/util"
	"time"

	// "limiu82214/lazyAppleMusic/internal/bridge"
	"github.com/charmbracelet/bubbles/timer"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var playingDebug = false

type PlayingTui interface {
	tea.Model
	Width(width int) PlayingTui
	Height(height int) PlayingTui
	GetCurrentTrack() model.Track
}

type playingTui struct {
	dump              io.Writer
	appleMusic        bridge.PlayerBridge
	playingTrackTimer timer.Model

	style    lipgloss.Style
	track    model.Track
	albumImg string
}

func newPlayingTui(dump io.Writer, bridge bridge.PlayerBridge) PlayingTui {
obj := &playingTui{
		dump:       dump,
		appleMusic: bridge,
		style: lipgloss.NewStyle().
			Align(lipgloss.Center).
			Border(lipgloss.RoundedBorder()),

		playingTrackTimer: timer.NewWithInterval(0, 200*time.Millisecond),
		track:             model.Track{},
		albumImg:          "󰎃",
	}
	if !playingDebug {
		obj.dump = io.Discard
	}
	return obj

}

// ======= MAIN

func (m *playingTui) Init() tea.Cmd {
	return nil
}

func (m *playingTui) View() string {
	// Track line
	viewStr := m.track.Name + " — " + m.track.Artist
	if m.track.Favorited {
		viewStr += " (" + constant.Favorite + ")"
	} else {
		viewStr += " (" + constant.Unfavorite + ")"
	}
	// Time/progress
	total := int(m.track.Duration)
	if total < 0 {
		total = 0
	}
	remaining := int(m.playingTrackTimer.Timeout.Seconds())
	if remaining < 0 {
		remaining = 0
	}
	played := total - remaining
	if played < 0 {
		played = 0
	}
	percent := 0
	if total > 0 {
		percent = int(float64(played) * 100.0 / float64(total))
		if percent > 100 {
			percent = 100
		}
	}
	progress := util.ProgressBarUi(percent, int(float64(m.style.GetWidth())*0.8))
	timeStr := util.FormatClock(played) + " / " + util.FormatClock(total)

	// Compose
	if m.style.GetWidth() >= 60 {
		// Split layout: album on left, info/progress on right
		leftWidth := m.style.GetWidth() / 2
		if leftWidth < 20 {
			leftWidth = 20
		}
		rightWidth := m.style.GetWidth() - leftWidth
		// limit progress width to right pane width minus some padding
		progress = util.ProgressBarUi(percent, int(float64(rightWidth)*0.9))
		right := viewStr + "\n" + progress + "\n" + timeStr
		leftBox := lipgloss.NewStyle().Width(leftWidth).Align(lipgloss.Center).Render(m.albumImg)
		rightBox := lipgloss.NewStyle().Width(rightWidth).Align(lipgloss.Left).Render(right)
		return m.style.Render(lipgloss.JoinHorizontal(lipgloss.Top, leftBox, rightBox))
	}
	content := m.albumImg + "\n" + progress + "\n" + viewStr + "\n" + timeStr
	return m.style.Render(content)
}

func (m *playingTui) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.dump != nil {
		// spew.Fprintln(m.dump, "playing", msg)
	}

	switch msg := msg.(type) {
	case constant.EventUpdateTrackData:
		m.track = model.Track(msg)
	case constant.EventUpdateCurrentAlbumImg:
		m.albumImg = string(msg)
case constant.EventUpdatePlayerPosition:
		pos := int(msg)
		m.playingTrackTimer = timer.NewWithInterval(time.Duration(int(m.track.Duration)-pos)*time.Second, 200*time.Millisecond)
		return m, m.playingTrackTimer.Init()
	case constant.EventFavoriteTrackId:
		if m.track.Id == string(msg) {
			if m.track.Favorited {
				m.track.Favorited = false
			} else {
				m.track.Favorited = true
			}
			return m, nil
		}

	case timer.TickMsg:
		switch msg.ID {
		case m.playingTrackTimer.ID():
			var cmd tea.Cmd
			m.playingTrackTimer, cmd = m.playingTrackTimer.Update(msg)
			return m, cmd
		}
	case timer.TimeoutMsg:
		switch msg.ID {
		case m.playingTrackTimer.ID():
			return m, nil
		}
	case constant.StyleMsg:
		m.style = msg.Style
	}

	return m, nil
}

// ======= Other
func (m *playingTui) Width(width int) PlayingTui {
	m.style = m.style.Width(width)
	return m
}
func (m *playingTui) Height(height int) PlayingTui {
	m.style = m.style.Height(height)
	return m
}
func (m playingTui) GetCurrentTrack() model.Track {
	return m.track
}
