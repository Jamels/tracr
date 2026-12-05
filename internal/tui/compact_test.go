package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/Jamels/tracr/internal/storage"
)

func TestCompactScopeCannotAuthorizeProbe(t *testing.T) {
	for _, size := range [][2]int{{47, 24}, {80, 15}} {
		m := newModel(nil, storage.Defaults(), Options{Demo: true})
		press(m, '2')
		m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
		if m.page != scope {
			t.Fatalf("setup did not reach scope: %s", m.page)
		}
		m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		if !strings.Contains(m.View().Content, "Resize") {
			t.Fatalf("fallback not visible at %v", size)
		}
		_, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
		if m.page != scope || m.cancel != nil || cmd != nil {
			t.Fatalf("hidden scope accepted confirmation at %v; screen is %s", size, m.page)
		}
		m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
		if m.page != target {
			t.Fatalf("Escape did not return to target at %v", size)
		}
	}
}
