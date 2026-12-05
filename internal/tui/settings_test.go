package tui

import (
	"strings"
	"testing"

	"github.com/Jamels/tracr/internal/storage"
)

func TestSettingsOverviewShowsCurrentValues(t *testing.T) {
	cfg := storage.Settings{Target: "service.example", Timeout: 11, Raw: true, Theme: "light", Retention: 42}
	m := newModel(nil, cfg, Options{NoColor: true})
	press(m, '7')
	frame := m.View().Content
	for _, expected := range []string{"service.example", "11 s", "Raw metadata", "light", "42 days"} {
		if !strings.Contains(frame, expected) {
			t.Errorf("Settings overview missing %q", expected)
		}
	}
}

func TestSettingsOverviewShowsBuiltInDestination(t *testing.T) {
	m := newModel(nil, storage.Defaults(), Options{NoColor: true})
	press(m, '7')
	if !strings.Contains(m.View().Content, "google.com") {
		t.Fatal("Settings did not show the built-in destination")
	}
}
