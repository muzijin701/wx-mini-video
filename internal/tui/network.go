package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/muzijin701/wx-mini-video/internal/app"
	"time"
)

type networkMsg struct {
	generation int
	err        error
}
type networkStoppedMsg struct{ err error }

func watchNetwork(runtime *app.Runtime, generation int) tea.Cmd {
	return func() tea.Msg {
		time.Sleep(2 * time.Second)
		return networkMsg{generation: generation, err: runtime.CheckNetwork()}
	}
}
