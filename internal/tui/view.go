package tui

import (
	"fmt"
	"image/color"
	"os"
	"runtime"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/Jamels/tracr/internal/diagnostics"
	"github.com/Jamels/tracr/internal/reports"
	"github.com/charmbracelet/x/ansi"
)

var version = "0.1.0"

type theme struct {
	canvas, surface, foreground, muted, rule, accent, success, warning, failure color.Color
}

var grid = theme{
	lipgloss.Color("#080B10"), lipgloss.Color("#10242D"), lipgloss.Color("#DCECF2"), lipgloss.Color("#94A3B8"),
	lipgloss.Color("#304752"), lipgloss.Color("#55DDF5"), lipgloss.Color("#65CFA0"), lipgloss.Color("#FFB547"), lipgloss.Color("#FF3545"),
}
var light = theme{
	lipgloss.Color("#F5F8FB"), lipgloss.Color("#E0EEF4"), lipgloss.Color("#12252F"), lipgloss.Color("#435A67"),
	lipgloss.Color("#A0B2BE"), lipgloss.Color("#006377"), lipgloss.Color("#006345"), lipgloss.Color("#804600"), lipgloss.Color("#A1132D"),
}

func (m *model) themeName() string {
	if m.opts.Theme != "" {
		return m.opts.Theme
	}
	return m.cfg.Theme
}

func (m *model) palette() theme {
	_, noColor := os.LookupEnv("NO_COLOR")
	if m.opts.NoColor || m.themeName() == "mono" || noColor || os.Getenv("TERM") == "dumb" {
		return theme{}
	}
	if m.themeName() == "light" || m.themeName() == "auto" && !m.dark {
		return light
	}
	return grid
}

func paint(s string, c color.Color) string {
	if c == nil {
		return s
	}
	return lipgloss.NewStyle().Foreground(c).Render(s)
}

func (m *model) clip(s string, w int) string {
	ellipsis := "…"
	if m.opts.ASCII {
		ellipsis = "..."
	}
	return ansi.Truncate(s, max(1, w), ellipsis)
}

func (m *model) widthText(s string) string {
	if !m.opts.ASCII {
		return s
	}
	return strings.NewReplacer("—", "-", "–", "-", "…", "...", "→", "->", "·", "/", "─", "-").Replace(s)
}

func keyHint(k, text string) string {
	names := map[string]string{enter: "Enter", escape: "Esc", up: "Up", down: "Down", up + "/" + down: "Up/Down", interrupt: "Ctrl+C", quit: "Q", "pgup": "PgUp", "pgdown": "PgDn"}
	if v, ok := names[k]; ok {
		k = v
	}
	return "[" + k + "] " + text
}

func hints(values ...string) string {
	out := make([]string, 0, len(values)/2)
	for i := 0; i+1 < len(values); i += 2 {
		out = append(out, keyHint(values[i], values[i+1]))
	}
	return strings.Join(out, "   ")
}

func (m *model) footer() string {
	switch m.page {
	case menu:
		return hints("1-8", "Select", up+"/"+down, "Navigate", question, "Help", zero, "Exit")
	case target, edit, rename:
		return hints(enter, "Continue", escape, "Back", interrupt, "Exit")
	case scope:
		return hints(enter, "Run checks", "Up/Down", "Scroll", escape, "Back", zero, "Menu")
	case running:
		return hints(escape, "Cancel", interrupt, "Exit")
	case result:
		if m.session.Mode == diagnostics.SurveyMode {
			if m.width < 60 {
				return hints("Enter", "Detail", "R", "Repeat", "E", "Export", "0", "Menu")
			}
			return hints("Enter", "Detail", "R", "Repeat", "E", "Export", "Esc", "Back", "0", "Menu")
		}
		return hints("1-3", "Select", "PgUp/PgDn", "Scroll", escape, "Back", zero, "Menu")
	case evidence:
		return hints("Left/Right", "Stage", "Up/Down", "Scroll", escape, "Back", zero, "Menu")
	case comparison:
		return hints("E", "Export", "Up/Down", "Scroll", escape, "Back", zero, "Menu")
	case compare:
		if len(m.rows) == 0 {
			return hints("1", "Survey", escape, "Back", zero, "Menu")
		}
		return hints(enter, "Select", "Up/Down", "Navigate", escape, "Back", zero, "Menu")
	case list:
		if len(m.rows) == 0 {
			return hints("1", "Survey", escape, "Back", zero, "Menu")
		}
		if m.opts.Demo {
			return hints(enter, "Inspect", "E", "Export", zero, "Menu")
		}
		return hints(enter, "Inspect", "E", "Export", "N", "Network name", "R", "Rename", "D", "Delete", zero, "Menu")
	case busy:
		return hints(interrupt, "Exit")
	case failure:
		if m.retry != nil {
			return hints(enter, "Retry", escape, "Back", zero, "Menu")
		}
	}
	return hints(escape, "Back", zero, "Menu")
}

func (m *model) View() tea.View {
	t := m.palette()
	if m.tooSmall() {
		s := "TRACR · Resize terminal to at least 48 × 16"
		if m.opts.Demo {
			s = "TRACR / DEMO · Resize terminal"
		}
		v := tea.NewView(m.clip(m.widthText(s), m.width) + "\n" + m.clip(hints(escape, "Back", interrupt, "Exit"), m.width))
		v.AltScreen = true
		return v
	}
	pad := 2
	if m.width < 80 {
		pad = 1
	}
	w := min(96, m.width-2*pad)
	h := m.height
	header := m.title()
	right := ""
	if m.page == menu {
		right = "v" + version
	}
	if m.page == result {
		right = reports.Badge(m.session)
	}
	if m.page == running {
		if m.plan.Mode == diagnostics.SurveyMode {
			right = fmt.Sprintf("%d of %d", len(m.session.Probes), len(m.plan.Survey))
		} else {
			right = fmt.Sprintf("%d of %d", len(m.session.Probes), 4*len(m.plan.Targets)+m.localCount())
		}
	}
	if m.opts.Demo {
		if right != "" {
			right = "DEMO / " + right
		} else {
			right = "DEMO"
		}
	}
	header = m.clip(header, w-ansi.StringWidth(right)-2)
	gap := max(1, w-ansi.StringWidth(header)-ansi.StringWidth(right))
	if right != "" {
		header = paint(header, t.accent) + strings.Repeat(" ", gap) + paint(right, t.muted)
	} else {
		header = paint(header, t.accent)
	}
	line := "─"
	if m.opts.ASCII {
		line = "-"
	}
	rule := paint(strings.Repeat(line, w), t.rule)
	lines := []string{header}
	if m.page == menu {
		lines = append(lines, paint("Network diagnostics", t.muted))
	}
	lines = append(lines, rule, "")
	body := m.body(w, max(1, h-len(lines)-4), t)
	if m.notice != "" {
		body = append(body, "", paint(m.clip(m.widthText(m.notice), w), t.warning))
	}
	room := h - len(lines) - 3
	if len(body) > room {
		offset := m.scroll
		if m.page == list || m.page == compare || m.page == menu || m.page == settings || m.isEditing() {
			offset = 0
		}
		if m.page == running {
			offset = max(0, len(body)-room)
		}
		start := min(offset, len(body)-room+1)
		end := min(len(body), start+room)
		body = append([]string(nil), body[start:end]...)
	}
	lines = append(lines, body...)
	for len(lines) < h-3 {
		lines = append(lines, "")
	}
	if m.page == menu {
		lines = append(lines, rule)
	} else {
		lines = append(lines, "")
	}
	lines = append(lines, paint(m.clip(m.footer(), w), t.muted))
	for i, s := range lines {
		if s != "" {
			lines[i] = strings.Repeat(" ", pad) + m.clip(m.widthText(s), w)
		}
	}
	v := tea.NewView(strings.Join(lines, "\n"))
	v.AltScreen = true
	v.BackgroundColor = t.canvas
	v.ForegroundColor = t.foreground
	if m.isEditing() {
		if c := m.input.Cursor(); c != nil {
			c.X += pad + 10
			c.Y = 3
			v.Cursor = c
		}
	}
	return v
}

func (m *model) localCount() int {
	if m.plan.Local {
		return 4
	}
	return 0
}

func (m *model) surveyRows(w, h int, t theme) []string {
	var lines []string
	add := func(s string) { lines = append(lines, s) }
	long := func(s string) { lines = append(lines, strings.Split(ansi.Wrap(m.widthText(s), w, ""), "\n")...) }
	var probes []diagnostics.Probe
	if m.page == running {
		probes = m.session.Probes
		if m.active.Stage != "" {
			long(fmt.Sprintf("Running %02d / %s", m.active.Endpoint, m.active.Stage))
		} else {
			add("Preparing survey.")
		}
	} else {
		long(m.session.SurveySummary)
		if line := networkLine(m.session); line != "" {
			long(line)
		}
		probes = m.session.Probes
	}
	add("")
	wide := w >= 75
	span := (w - 41) / 2
	format := func(test, outcome, evidence, interpretation string) string {
		return fmt.Sprintf("%-20s %-18s %-*s %s", test, outcome, span, m.clip(evidence, span), m.clip(interpretation, max(1, w-span-41)))
	}
	if wide {
		add(paint(format("Test", "Outcome", "Evidence", "Interpretation"), t.accent))
	} else {
		add(paint("Test / Outcome · Evidence · Interpretation", t.accent))
	}
	per := 1
	if !wide {
		per = 3
	}
	count := max(1, (h-len(lines)-2)/per)
	from := max(0, len(probes)-count)
	if m.page != running {
		from = min(from, max(0, m.row-count+1))
	}
	for i := from; i < min(len(probes), from+count); i++ {
		p := probes[i]
		mark := " "
		if m.page == result && i == m.row {
			mark = ">"
		}
		label := fmt.Sprintf("%s%02d / %s", mark, p.Endpoint, p.Stage)
		color := t.muted
		switch p.Outcome {
		case diagnostics.Available:
			color = t.success
		case diagnostics.Unreachable:
			color = t.failure
		case diagnostics.ExplicitDenied, diagnostics.TimedOut, diagnostics.Indeterminate:
			color = t.warning
		}
		if wide {
			add(paint(format(label, p.Outcome, p.Observation, p.Interpretation), color))
		} else {
			add(paint(label+" / "+p.Outcome, color))
			add("  " + m.clip(p.Observation, w-2))
			add("  " + m.clip(p.Interpretation, w-2))
		}
	}
	if m.page == result && len(probes) > 0 {
		add(fmt.Sprintf("Rows %d–%d of %d  ·  Up/Down to select", from+1, min(len(probes), from+count), len(probes)))
	}
	return lines
}

func networkLine(s diagnostics.Session) string {
	var fields []string
	if s.FriendlyNetwork != "" {
		fields = append(fields, s.FriendlyNetwork)
	}
	if n := s.Network; n != nil {
		for _, value := range []struct{ label, text string }{{"Network", n.Name}, {"Interface", n.Interface}, {"Gateway", n.Gateway}} {
			if value.text == "" {
				value.text = "unavailable"
			}
			fields = append(fields, value.label+": "+value.text)
		}
	}
	return diagnostics.Clean(strings.Join(fields, "  /  "), 512)
}

func (m *model) body(w, h int, t theme) []string {
	var lines []string
	add := func(s string) { lines = append(lines, s) }
	long := func(s string) {
		s = diagnostics.Clean(s, 8192)
		for _, part := range strings.Split(ansi.Wrap(m.widthText(s), w, ""), "\n") {
			add(part)
		}
	}
	pick := func(i int, n, label string) {
		mark := " "
		if i == m.row {
			mark = ">"
		}
		row := mark + " " + paint(n, t.accent) + "  " + label
		if i == m.row && t.surface != nil {
			base := lipgloss.NewStyle().Background(t.surface)
			row = base.Render(mark+" ") + base.Foreground(t.accent).Render(n) + base.Render("  "+label+" ")
		}
		add(row)
	}
	switch m.page {
	case menu:
		for i, label := range modules {
			n := fmt.Sprint(i + 1)
			if i == len(modules)-1 {
				n = zero
			}
			pick(i, n, label)
		}
	case target, edit, rename:
		label := "Target"
		if m.page == edit {
			label = "Value"
		}
		if m.page == rename {
			label = "Label"
			if m.namingNetwork {
				label = "Network"
			}
		}
		if m.page == target && m.mode == modules[profileModule] {
			label = "Profile"
		}
		if m.page == target && m.mode == diagnostics.SurveyMode {
			label = "Profile"
		}
		field := paint("[", t.accent) + " " + ansi.Strip(m.input.View()) + " " + paint("]", t.accent)
		add(fmt.Sprintf("%-8s%s", label, field))
		add("")
		if m.page == edit {
			long(m.fieldDescription())
		} else if m.page == rename && m.namingNetwork {
			long("Friendly network name, stored locally and omitted from exports. Leave blank to clear.")
		} else if m.mode == diagnostics.SurveyMode {
			long("Enter a local survey JSON profile path or leave blank for the default. Review destinations and tests before confirming.")
		} else if m.mode == modules[profileModule] {
			long("Use a local v1 JSON profile. Its endpoints will be shown before any request.")
		} else {
			long("Enter an authorized destination. No requests are sent until you confirm.")
		}
	case scope:
		if m.plan.Mode == diagnostics.SurveyMode || m.pendingSurvey.Mode == diagnostics.SurveyMode {
			plan := m.plan
			if m.pendingSurvey.Mode == diagnostics.SurveyMode {
				plan = m.pendingSurvey
			}
			long("Profile: " + plan.Profile)
			long(fmt.Sprintf("Scope: %d tests; %d s per test. Review every row before running.", len(plan.Survey), int(plan.Timeout.Seconds())))
			for _, check := range plan.Survey {
				long(fmt.Sprintf("%02d / %s — %s", check.Endpoint, check.Test, plan.SurveyScope(check)))
			}
			long("No redirects, authentication or direct fallback around configured routes. Authorized destinations only.")
			if m.opts.Demo {
				add("Offline demo. No network activity.")
			}
			break
		}
		if m.plan.Profile != "" {
			long("Profile: " + m.plan.Profile)
			if m.plan.Description != "" {
				long(m.plan.Description)
			}
			add("")
		}
		for i, target := range m.plan.Targets {
			expected := ""
			if target.Expected != 0 {
				expected = fmt.Sprintf("; expect %d", target.Expected)
			}
			long(fmt.Sprintf("%d  HEAD %s  [%s%s]", i+1, target.URL.String(), target.Checks(), expected))
		}
		if m.plan.Local {
			add("Local checks: interfaces, default route, resolvers and proxy settings.")
		}
		add("")
		add(fmt.Sprintf("Timeout: %d s per stage. No redirects or authentication.", int(m.plan.Timeout.Seconds())))
		long("Route: system-selected; supported HTTP(S) environment proxy respected.")
		long("Only test services and networks you are authorized to test.")
		if m.opts.Demo {
			add("Demo only. No network activity.")
		}
	case running, result:
		if m.session.Mode == diagnostics.SurveyMode {
			lines = m.surveyRows(w, h, t)
			break
		}
		if line := networkLine(m.session); m.page == result && line != "" {
			long(line)
		}
		if len(m.session.Targets) > 0 {
			add(strings.Join(m.session.Targets, "  /  "))
		}
		add(fmt.Sprintf("%-*s %9s %14s", max(12, w-25), "Stage", "Time", "Result"))
		probes := m.session.Probes
		if m.page == running {
			probes = append([]diagnostics.Probe(nil), probes...)
			if m.active.Stage != "" {
				probes = append(probes, m.active)
			}
			for i := range m.plan.Targets {
				stages := []string{"DNS", "TCP", "TLS", "HTTP"}
				for _, stage := range stages {
					found := false
					for _, p := range probes {
						if p.Endpoint == i+1 && p.Stage == stage {
							found = true
							break
						}
					}
					if stage == "DNS" {
						for _, p := range probes {
							if p.Endpoint == i+1 && p.Stage == "Route" {
								found = true
								break
							}
						}
					}
					if !found {
						probes = append(probes, diagnostics.Probe{Endpoint: i + 1, Stage: stage, Status: diagnostics.Pending})
					}
				}
			}
		}
		for _, p := range probes {
			stage := p.Stage
			if len(m.session.Targets) > 1 && p.Endpoint > 0 {
				stage = fmt.Sprintf("%d / %s", p.Endpoint, stage)
			}
			c := t.muted
			switch p.Status {
			case diagnostics.Pass:
				c = t.success
			case diagnostics.Fail:
				c = t.failure
			case diagnostics.Denied, diagnostics.Timeout, diagnostics.Inconclusive, diagnostics.Canceled:
				c = t.warning
			case diagnostics.Running:
				c = t.accent
			}
			elapsed := m.widthText(reports.Elapsed(p))
			value := reports.Value(p)
			row := fmt.Sprintf("%-*s %s %s", max(12, w-25), stage, strings.Repeat(" ", max(0, 9-ansi.StringWidth(elapsed)))+paint(elapsed, t.muted), strings.Repeat(" ", max(0, 14-ansi.StringWidth(value)))+paint(value, c))
			add(row)
		}
		add("")
		if m.page == running {
			if m.active.Stage != "" {
				add(fmt.Sprintf("Waiting for %s. Configured timeout: %d s.", m.active.Stage, m.session.TimeoutSeconds))
			} else {
				add("Preparing checks and recording.")
			}
		} else {
			add(paint("Finding", t.accent))
			if f := primary(m.session); f != nil {
				long(f.Summary)
				if f.Limitation != "" {
					long(f.Limitation)
				}
			} else {
				long("No conclusive observations were recorded.")
			}
			add("")
			for i, v := range []string{"View evidence", "Export report", "Repeat diagnosis"} {
				pick(i, fmt.Sprint(i+1), v)
			}
		}
	case evidence:
		p := m.session.Probes[m.evidenceIndex]
		add(fmt.Sprintf("%d of %d observations   /   %s", m.evidenceIndex+1, len(m.session.Probes), reports.Value(p)))
		add("")
		long("Observation  " + p.Observation)
		long("Source       " + p.Source)
		if p.Endpoint > 0 && p.Endpoint <= len(m.session.Routes) {
			long("Route        " + m.session.Routes[p.Endpoint-1])
		}
		long("Elapsed      " + reports.Elapsed(p))
		if p.Outcome != "" {
			if p.Endpoint > 0 && p.Endpoint <= len(m.session.Targets) {
				long("Destination  " + m.session.Targets[p.Endpoint-1])
			}
			long("Interpretation  " + p.Interpretation)
			if p.AltSvcH3 != "" {
				long("Alt-Svc h3   " + p.AltSvcH3)
			}
		}
		for _, f := range m.session.Findings {
			if f.Probe == m.evidenceIndex {
				long("Confidence   " + f.Confidence)
				break
			}
		}
		if p.Limitation != "" {
			long("Limitations  " + p.Limitation)
		}
		if p.Detail != "" {
			add("")
			long("Detail       " + p.Detail)
		}
		if p.Trust != "" {
			add("")
			long("Trust        " + p.Trust)
		}
		if p.Hostname != "" {
			long("Hostname     " + p.Hostname)
		}
		if version, alpn, show := reports.TLSNegotiation(p); show {
			long("Protocol     " + version + " / ALPN " + alpn)
		}
		for i, c := range p.Chain {
			add("")
			add(fmt.Sprintf("Certificate %d", i+1))
			if c.Subject != "" {
				long("Subject      " + c.Subject)
				long("Issuer       " + c.Issuer)
				long("Names        " + strings.Join(c.Names, ", "))
				long("SHA-256      " + c.Fingerprint)
			}
			long("Validity     " + c.NotBefore.Format("2006-01-02") + " to " + c.NotAfter.Format("2006-01-02"))
			at := m.session.Started
			if c.NotAfter.Before(at) {
				long("Warning      Expired when observed.")
			} else if c.NotAfter.Sub(at) < 30*24*time.Hour {
				long("Warning      Expires within 30 days of observation.")
			}
		}
	case list, compare:
		if len(m.rows) == 0 {
			add("No recordings yet.")
			add("")
			add("  1  Network Policy Survey")
			break
		}
		if m.page == compare {
			if m.base == "" {
				add("Select the baseline recording.")
			} else {
				add("Baseline " + m.base[:min(8, len(m.base))] + " selected. Select the comparison.")
			}
		}
		add(fmt.Sprintf("  %-9s %-*s %-10s  %s", "ID", max(8, w-34), "Label", "Date", "Status"))
		count := max(1, h-3)
		first := max(0, m.row-count+1)
		for i := first; i < min(len(m.rows), first+count); i++ {
			r := m.rows[i]
			mark := " "
			if i == m.row {
				mark = ">"
			}
			title := r.Label
			if r.FriendlyNetwork != "" {
				title = r.FriendlyNetwork + " / " + title
			}
			label := m.clip(diagnostics.Clean(title, 160), max(8, w-34))
			padding := strings.Repeat(" ", max(0, w-34-ansi.StringWidth(label)))
			s := "Complete"
			if r.Partial {
				s = "Partial"
			}
			add(fmt.Sprintf("%s %-9s %s%s %-10s  %s", mark, r.ID[:min(8, len(r.ID))], label, padding, r.Date[:min(10, len(r.Date))], s))
		}
	case comparison:
		localLabel := func(id, network string, partial bool) string {
			if network != "" {
				return diagnostics.Clean(network, 80) + " / " + reports.RecordingLabel(id, partial)
			}
			return reports.RecordingLabel(id, partial)
		}
		long("Baseline     " + localLabel(m.diff.Baseline, m.diff.BaselineNetwork, m.diff.BaselinePartial))
		long("Comparison   " + localLabel(m.diff.Comparison, m.diff.ComparisonNetwork, m.diff.ComparisonPartial))
		add("")
		add(fmt.Sprintf("%d comparable checks; %d changed observations.", m.diff.Count, len(m.diff.Changed)))
		long("A difference does not establish a policy change.")
		if len(m.diff.Changed) > 0 {
			add("")
			add(paint("Changed", t.accent))
		}
		for _, d := range m.diff.Changed {
			long(d.Check + ": " + d.Baseline + " → " + d.Comparison)
		}
		if len(m.diff.Incomparable) > 0 {
			add("")
			add(paint("Missing or incomparable", t.warning))
		}
		for _, s := range m.diff.Incomparable {
			long(s)
		}
	case export:
		add("Default exports omit identifying network metadata.")
		add("Created in the current directory; existing files are not overwritten.")
		add("")
		pick(0, "1", "Markdown")
		pick(1, "2", "JSON")
	case del:
		long("Delete " + m.rows[m.selected].Label + "? This cannot be undone.")
		add("")
		pick(0, "1", "Cancel")
		pick(1, "2", "Delete recording")
	case settings:
		privacy := "Redacted"
		if m.cfg.Raw {
			privacy = "Raw metadata"
		}
		retention := fmt.Sprintf("%d days", m.cfg.Retention)
		if m.cfg.Retention == 0 {
			retention = "Off"
		}
		values := []string{m.liveDestination(), fmt.Sprintf("%d s", m.cfg.Timeout), privacy, m.cfg.Theme, retention}
		for i, label := range settingNames {
			pick(i, fmt.Sprint(i+1), fmt.Sprintf("%-22s %s", label, diagnostics.Clean(values[i], 2048)))
		}
	case failure:
		long(m.err)
	case busy:
		add("Working…")
	case help:
		add(string(m.previous))
		add("")
		if m.previous == menu {
			long("Choose a numbered mode or move with Up and Down, then press Enter.")
		} else if m.previous == evidence {
			long("Use Left and Right for the previous or next probe. Up and Down scroll the evidence.")
		} else {
			long("Use the key hints at the bottom. Escape returns to the previous screen; 0 returns to the main menu.")
		}
		add("")
		add("Q exits outside input. Ctrl+C cancels diagnostics and exits.")
		add("Runtime: " + runtime.GOOS + " / " + runtime.GOARCH)
	}
	return lines
}

func primary(s diagnostics.Session) *diagnostics.Finding {
	for _, f := range s.Findings {
		switch s.Probes[f.Probe].Status {
		case diagnostics.Fail, diagnostics.Denied, diagnostics.Timeout, diagnostics.Canceled:
			return &f
		}
	}
	if len(s.Findings) > 0 {
		return &s.Findings[0]
	}
	return nil
}
