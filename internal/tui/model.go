package tui

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/Jamels/tracr/internal/diagnostics"
	"github.com/Jamels/tracr/internal/reports"
	"github.com/Jamels/tracr/internal/storage"
)

type screen string

const (
	menu       screen = "Main menu"
	target     screen = "Target"
	scope      screen = "Scope"
	running    screen = "Progress"
	result     screen = "Result"
	evidence   screen = "Evidence"
	export     screen = "Export report"
	list       screen = "Saved reports"
	compare    screen = "Compare recordings"
	comparison screen = "Comparison"
	settings   screen = "Settings"
	edit       screen = "Edit"
	rename     screen = "Rename recording"
	del        screen = "Delete recording"
	failure    screen = "Error"
	help       screen = "Help"
	busy       screen = "Working"
)

const (
	enter     = "enter"
	escape    = "esc"
	up        = "up"
	down      = "down"
	zero      = "0"
	quit      = "q"
	interrupt = "ctrl+c"
	question  = "?"
)

const (
	surveyModule = iota
	diagnoseModule
	traceModule
	certModule
	profileModule
	compareModule
	savedModule
	settingsModule
	exitModule
)

var modules = []string{diagnostics.SurveyMode, "Diagnose network", "Trace connection", "Inspect certificates", "Test application", "Compare recordings", "Saved reports", "Settings", "Exit"}
var settingNames = []string{"Diagnostic targets", "Probe timeouts", "Privacy", "Appearance", "Storage and retention"}

type Options struct {
	Demo, ASCII, NoColor bool
	Theme                string
}

type model struct {
	store                                          *storage.Store
	cfg                                            storage.Settings
	opts                                           Options
	demoSessions                                   map[string]diagnostics.Session
	page, previous, listPage, exportBack, editBack screen
	mode                                           string
	input                                          textinput.Model
	plan                                           diagnostics.Plan
	pendingSurvey                                  diagnostics.Plan
	lastPlan                                       diagnostics.Plan
	lastPlanID                                     string
	repeatTimeout                                  time.Duration
	scopeBack                                      screen
	repeatBackRow                                  int
	fromSaved                                      bool
	namingNetwork                                  bool
	repeatSurvey                                   *diagnostics.SurveyCheck
	row, scroll, selected, setting, evidenceIndex  int
	width, height                                  int
	dark                                           bool
	session                                        diagnostics.Session
	diff                                           reports.Comparison
	rows                                           []storage.Row
	base                                           string
	runs                                           <-chan update
	cancel                                         context.CancelFunc
	quitting                                       bool
	active                                         diagnostics.Probe
	notice                                         string
	err                                            string
	retry                                          func() tea.Cmd
}

type update struct {
	event   *diagnostics.Event
	session diagnostics.Session
	err     error
}
type loaded struct {
	rows []storage.Row
	err  error
}
type opened struct {
	record diagnostics.Session
	other  *diagnostics.Session
	err    error
}
type done struct {
	next   screen
	notice string
	err    error
}
type profileLoaded struct {
	plan diagnostics.Plan
	err  error
}

func Run(store *storage.Store, cfg storage.Settings, opts Options) error {
	// quic-go logs socket buffer tuning warnings to stderr, outside the alternate-screen renderer.
	if err := os.Setenv("QUIC_GO_DISABLE_RECEIVE_BUFFER_WARNING", "true"); err != nil {
		return err
	}
	m := newModel(store, cfg, opts)
	defer func() {
		if m.cancel != nil {
			m.cancel()
		}
	}()
	_, err := tea.NewProgram(m, tea.WithOutput(terminalOutput(os.Stdout))).Run()
	return err
}

func newModel(store *storage.Store, cfg storage.Settings, opts Options) *model {
	m := &model{store: store, cfg: cfg, opts: opts, page: menu, width: 80, height: 24, dark: true}
	if opts.Demo {
		m.demoSessions = map[string]diagnostics.Session{}
		for i := 0; i < 5; i++ {
			s := diagnostics.Demo(i)
			m.demoSessions[s.ID] = s
		}
		s := diagnostics.DemoSurvey(diagnostics.DemoSurveyPlan())
		m.demoSessions[s.ID] = s
	}
	return m
}

func (m *model) Init() tea.Cmd {
	if m.themeName() == "auto" && !m.opts.NoColor {
		return tea.RequestBackgroundColor
	}
	return nil
}

func (m *model) goTo(p screen) {
	m.page, m.row, m.scroll, m.notice = p, 0, 0, ""
}

func (m *model) form(p screen, value, placeholder string) tea.Cmd {
	m.goTo(p)
	m.input = textinput.New()
	m.input.Prompt = ""
	m.input.Placeholder = placeholder
	m.input.CharLimit = 2048
	m.input.SetVirtualCursor(false)
	m.input.SetWidth(m.inputWidth())
	m.input.SetValue(value)
	m.input.CursorEnd()
	m.input.Focus()
	return nil
}

func (m *model) isEditing() bool { return m.page == target || m.page == edit || m.page == rename }

func (m *model) tooSmall() bool { return m.width < 48 || m.height < 16 }

func (m *model) inputWidth() int { return min(62, max(16, m.width-18)) }

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch x := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = x.Width, x.Height
		m.input.SetWidth(m.inputWidth())
	case tea.BackgroundColorMsg:
		m.dark = x.IsDark()
	case update:
		if m.page != running {
			break
		}
		if x.event != nil {
			if x.event.Completed {
				m.session.Probes = append(m.session.Probes, x.event.Probe)
				if m.active.Stage == x.event.Probe.Stage {
					m.active = diagnostics.Probe{}
				}
			} else {
				m.active = x.event.Probe
			}
			cmd = waitUpdate(m.runs)
		} else {
			m.cancel = nil
			if m.quitting {
				return m, tea.Quit
			}
			m.session = x.session
			m.goTo(result)
			if x.err != nil {
				m.notice = "Recording failed; export is still available."
			} else if !m.opts.Demo {
				m.notice = "Recorded locally."
			}
		}
	case loaded:
		if x.err != nil {
			m.showError("Could not load recordings.", m.listPage, func() tea.Cmd { return m.load(m.listPage) })
		} else {
			m.rows = x.rows
			m.goTo(m.listPage)
		}
	case opened:
		if x.err != nil {
			m.showError("Could not open recording.", m.listPage, nil)
		} else if x.other != nil {
			m.diff = reports.Compare(x.record, *x.other)
			m.goTo(comparison)
		} else {
			m.session = x.record
			m.savedResult()
		}
	case exportOpened:
		if x.err != nil {
			m.showError("Could not load recording for export.", list, nil)
		} else {
			m.session = x.record
			m.goTo(export)
		}
	case settingsSaved:
		if x.err != nil {
			m.showError("Could not save settings.", settings, nil)
		} else {
			m.cfg = x.cfg
			m.goTo(settings)
			m.notice = "Settings saved."
		}
	case done:
		if x.err != nil {
			m.showError(x.err.Error(), x.next, nil)
		} else if x.next == list {
			cmd = m.load(list)
		} else {
			m.goTo(x.next)
			m.notice = x.notice
		}
	case profileLoaded:
		if x.err != nil {
			m.notice = x.err.Error()
			m.page = target
		} else {
			m.profileScope(x.plan)
		}
	case tea.KeyPressMsg:
		cmd = m.key(x)
	case tea.PasteMsg:
		if m.isEditing() && !m.tooSmall() {
			m.input, cmd = m.input.Update(tea.PasteMsg{Content: diagnostics.Clean(x.Content, 2048)})
		}
	}
	return m, cmd
}

func (m *model) key(k tea.KeyPressMsg) tea.Cmd {
	s := strings.ToLower(k.String())
	if s == interrupt {
		if m.cancel != nil {
			m.quitting = true
			m.cancel()
			return nil
		}
		return tea.Quit
	}
	if m.tooSmall() {
		switch s {
		case quit:
			if m.page != running {
				return tea.Quit
			}
		case zero:
			if m.isEditing() {
				return nil
			}
		case escape:
		default:
			return nil
		}
	}
	if m.isEditing() {
		switch s {
		case enter:
			return m.submit()
		case escape:
			return m.back()
		default:
			var cmd tea.Cmd
			m.input, cmd = m.input.Update(k)
			return cmd
		}
	}
	if m.page == running {
		if s == escape || s == zero || s == quit {
			if m.cancel != nil {
				m.cancel()
				m.notice = "Canceling…"
			}
		}
		return nil
	}
	if m.page == busy {
		return nil
	}
	switch s {
	case zero:
		if m.page == menu {
			return tea.Quit
		}
		m.goTo(menu)
		return nil
	case quit:
		return tea.Quit
	case escape:
		return m.back()
	case question:
		if m.page != help {
			m.previous = m.page
			m.page = help
			m.scroll = 0
		}
		return nil
	}
	if s == up || s == down {
		d := 1
		if s == up {
			d = -1
		}
		if n := m.choices(); n > 0 {
			m.row = max(0, min(m.row+d, n-1))
		} else {
			m.scroll = max(0, m.scroll+d)
		}
		return nil
	}
	if (m.page == list || m.page == compare) && len(m.rows) > 0 {
		id := m.rows[m.row].ID
		switch s {
		case enter:
			if m.page == compare && m.base == "" {
				m.base = id
				m.notice = "Baseline selected. Choose a different recording."
				return nil
			}
			if m.page == compare && m.base == id {
				m.notice = "Select a different recording."
				return nil
			}
			return m.open(id, m.base)
		case "e":
			if m.page == list {
				m.exportBack = list
				return m.openExport(id)
			}
		case "r":
			if m.page == list && !m.opts.Demo {
				m.selected = m.row
				m.namingNetwork = false
				return m.form(rename, m.rows[m.row].Label, "Session label")
			}
		case "n":
			if m.page == list && !m.opts.Demo {
				m.selected = m.row
				m.namingNetwork = true
				return m.form(rename, m.rows[m.row].FriendlyNetwork, "Friendly network name")
			}
		case "d":
			if m.page == list && !m.opts.Demo {
				m.selected = m.row
				m.goTo(del)
			}
		}
		return nil
	}
	if (m.page == list || m.page == compare) && len(m.rows) == 0 && s == "1" {
		return m.module(surveyModule)
	}
	if m.page == comparison && s == "e" {
		m.exportBack = comparison
		m.goTo(export)
		return nil
	}
	if m.page == evidence && (s == "left" || s == "right") {
		d := 1
		if s == "left" {
			d = -1
		}
		m.evidenceIndex = max(0, min(m.evidenceIndex+d, len(m.session.Probes)-1))
		m.scroll = 0
		return nil
	}
	if m.page == result && s == "pgdown" {
		m.scroll++
		return nil
	}
	if m.page == result && s == "pgup" {
		m.scroll = max(0, m.scroll-1)
		return nil
	}
	if m.page == result && m.session.Mode == diagnostics.SurveyMode {
		switch s {
		case "e", "2":
			m.exportBack = result
			m.goTo(export)
		case "r", "3":
			return m.repeatSelectedSurvey()
		case enter, "1":
			if m.row < len(m.session.Probes) {
				m.evidenceIndex = m.row
				m.goTo(evidence)
			}
		}
		return nil
	}
	if m.page == scope && s == enter {
		return m.start()
	}
	if m.page == failure && s == enter && m.retry != nil {
		return m.retry()
	}
	if s == enter && m.choices() > 0 {
		return m.choose(m.row)
	}
	if len(s) == 1 && s[0] >= '1' && s[0] <= '8' {
		i := int(s[0] - '1')
		if i < m.choices() {
			return m.choose(i)
		}
	}
	return nil
}

func (m *model) choices() int {
	switch m.page {
	case menu:
		return len(modules)
	case result:
		if m.session.Mode == diagnostics.SurveyMode {
			return len(m.session.Probes)
		}
		return 3
	case settings:
		return len(settingNames)
	case del:
		return 2
	case export:
		return 2
	case list, compare:
		return len(m.rows)
	}
	return 0
}

func (m *model) choose(i int) tea.Cmd {
	switch m.page {
	case menu:
		return m.module(i)
	case result:
		switch i {
		case 0:
			if len(m.session.Probes) > 0 {
				m.evidenceIndex = 0
				if m.mode == modules[certModule] {
					for j, p := range m.session.Probes {
						if p.Stage == "TLS" {
							m.evidenceIndex = j
							break
						}
					}
				}
				m.goTo(evidence)
			}
		case 1:
			m.exportBack = result
			m.goTo(export)
		case 2:
			if len(m.plan.Targets) > 0 {
				m.scopeBack = result
				m.goTo(scope)
			} else {
				return m.reenterRecording()
			}
		}
	case settings:
		m.setting = i
		values := []string{m.cfg.Target, strconv.Itoa(m.cfg.Timeout), strconv.FormatBool(m.cfg.Raw), m.cfg.Theme, strconv.Itoa(m.cfg.Retention)}
		return m.form(edit, values[i], "New value")
	case del:
		if i == 0 {
			return m.load(list)
		}
		id := m.rows[m.selected].ID
		return m.operation(list, "", func() error { return m.store.Delete(id) })
	case export:
		format := "markdown"
		if i == 1 {
			format = "json"
		}
		return m.exportReport(format)
	}
	return nil
}

const defaultDestination = "google.com"

func (m *model) liveDestination() string {
	if m.cfg.Target == "" {
		return defaultDestination
	}
	return m.cfg.Target
}

func (m *model) module(i int) tea.Cmd {
	m.mode = modules[i]
	m.base = ""
	m.repeatTimeout = 0
	m.repeatSurvey = nil
	m.pendingSurvey = diagnostics.Plan{}
	switch i {
	case compareModule:
		return m.load(compare)
	case savedModule:
		return m.load(list)
	case settingsModule:
		m.goTo(settings)
	case exitModule:
		return tea.Quit
	default:
		m.plan = diagnostics.Plan{}
		if i == surveyModule {
			return m.form(target, "", "Blank for default, or path to survey.json")
		}
		if i == profileModule {
			return m.form(target, "", "Path to profile.json")
		}
		value := m.liveDestination()
		if m.opts.Demo {
			value = "service.example"
		}
		return m.form(target, value, "example.com or https://example.com/")
	}
	return nil
}

func (m *model) reenterRecording() tea.Cmd {
	m.repeatTimeout = time.Duration(m.session.TimeoutSeconds) * time.Second
	if m.mode == modules[profileModule] {
		m.form(target, "", "Path to original profile.json")
		m.notice = "Choose the original profile to confirm its scope again."
	} else {
		m.form(target, "", "Original hostname or URL")
		m.notice = "Re-enter the original destination to confirm its scope again."
	}
	return nil
}

func (m *model) submit() tea.Cmd {
	value := strings.TrimSpace(m.input.Value())
	switch m.page {
	case target:
		if m.mode == diagnostics.SurveyMode {
			if m.opts.Demo {
				m.profileScope(diagnostics.DemoSurveyPlan())
			} else if value == "" {
				p, err := diagnostics.DefaultSurvey(m.cfg.Target, m.cfg.Timeout)
				if err != nil {
					m.notice = err.Error()
				} else {
					m.profileScope(p)
				}
			} else {
				m.goTo(busy)
				return func() tea.Msg { p, err := diagnostics.LoadSurveyProfile(value); return profileLoaded{p, err} }
			}
			return nil
		}
		if m.mode == modules[profileModule] && !m.opts.Demo {
			m.goTo(busy)
			return func() tea.Msg { p, err := diagnostics.LoadProfile(value); return profileLoaded{p, err} }
		}
		if m.mode == modules[profileModule] {
			value = "service.example"
		}
		t, err := diagnostics.ParseTarget(value)
		if err != nil {
			m.notice = err.Error()
			return nil
		}
		if m.mode == modules[certModule] && t.URL.Scheme != "https" {
			m.notice = "Certificate inspection requires an HTTPS target."
			return nil
		}
		timeout := m.repeatTimeout
		if timeout <= 0 {
			timeout = time.Duration(m.cfg.Timeout) * time.Second
		}
		m.plan = diagnostics.Plan{Mode: m.mode, Targets: []diagnostics.Target{t}, Timeout: timeout, Local: m.mode == modules[diagnoseModule]}
		m.scopeBack = target
		m.goTo(scope)
	case rename:
		id := m.rows[m.selected].ID
		if m.namingNetwork {
			return m.operation(list, "", func() error { return m.store.NameNetwork(id, value) })
		}
		return m.operation(list, "", func() error { return m.store.Rename(id, value) })
	case edit:
		return m.saveSetting(value)
	}
	return nil
}

func (m *model) profileScope(plan diagnostics.Plan) {
	if m.repeatSurvey != nil {
		recovered, ok := matchSurveyRepeat(plan, *m.repeatSurvey, m.session, m.store.Secret)
		if !ok {
			m.goTo(target)
			m.notice = "Use the original survey profile and destinations to repeat this test."
			return
		}
		recovered.Timeout = time.Duration(m.session.TimeoutSeconds) * time.Second
		m.scheduleSurveyRepeat(recovered, target)
		return
	}
	m.pendingSurvey = diagnostics.Plan{}
	m.plan = plan
	m.scopeBack = target
	m.goTo(scope)
}

func matchSurveyRepeat(plan diagnostics.Plan, selected diagnostics.SurveyCheck, session diagnostics.Session, secret []byte) (diagnostics.Plan, bool) {
	matches := func(p diagnostics.Plan) bool {
		key := diagnostics.NewSession("", p, secret).ComparableKey
		return key != "" && key == session.ComparableKey
	}
	for _, check := range plan.Survey {
		if check == selected && matches(plan) {
			return selectedSurvey(plan, check), true
		}
	}
	if len(session.SurveyChecks) == 1 {
		for _, check := range plan.Survey {
			if check.Test == selected.Test {
				candidate := selectedSurvey(plan, check)
				if matches(candidate) {
					return candidate, true
				}
			}
		}
	}
	return diagnostics.Plan{}, false
}

func selectedSurvey(plan diagnostics.Plan, check diagnostics.SurveyCheck) diagnostics.Plan {
	plan.Targets = []diagnostics.Target{plan.Targets[check.Endpoint-1]}
	plan.Survey = []diagnostics.SurveyCheck{{Endpoint: 1, Test: check.Test}}
	return plan
}

func (m *model) repeatSelectedSurvey() tea.Cmd {
	if m.row >= len(m.session.Probes) {
		return nil
	}
	p := m.session.Probes[m.row]
	check := diagnostics.SurveyCheck{Endpoint: p.Endpoint, Test: p.Stage}
	if len(m.plan.Targets) >= check.Endpoint && check.Endpoint > 0 {
		m.scheduleSurveyRepeat(selectedSurvey(m.plan, check), result)
		return nil
	}
	m.repeatSurvey = &check
	cmd := m.form(target, "", "Blank for default, or original survey.json")
	m.notice = "Reopen the original profile to confirm the selected test again."
	return cmd
}

func (m *model) scheduleSurveyRepeat(plan diagnostics.Plan, back screen) {
	m.repeatSurvey = nil
	m.pendingSurvey = plan
	m.scopeBack = back
	m.repeatBackRow = m.row
	m.goTo(scope)
}

func (m *model) back() tea.Cmd {
	switch m.page {
	case menu:
		return nil
	case target, settings, compare, list:
		m.goTo(menu)
	case help:
		m.page = m.previous
		m.scroll = 0
	case failure:
		m.goTo(m.previous)
	case scope:
		repeat := m.pendingSurvey.Mode == diagnostics.SurveyMode
		m.pendingSurvey = diagnostics.Plan{}
		m.goTo(m.scopeBack)
		if repeat && m.page == result {
			m.row = m.repeatBackRow
		}
	case edit:
		m.goTo(settings)
	case rename, del:
		m.goTo(list)
	case evidence:
		m.goTo(result)
		if m.session.Mode == diagnostics.SurveyMode {
			m.row = m.evidenceIndex
		}
	case export:
		m.goTo(m.exportBack)
	case comparison:
		m.base = ""
		return m.load(compare)
	case result:
		if m.fromSaved {
			return m.load(list)
		}
		m.goTo(menu)
	default:
		m.goTo(menu)
	}
	return nil
}

func (m *model) load(p screen) tea.Cmd {
	m.listPage = p
	m.goTo(busy)
	return func() tea.Msg {
		if !m.opts.Demo {
			rows, err := m.store.List()
			return loaded{rows, err}
		}
		rows := []storage.Row{}
		for i := 0; i < 5; i++ {
			s := diagnostics.Demo(i)
			rows = append(rows, storage.Row{ID: s.ID, Label: s.Label, Date: s.Started.Format("2006-01-02"), Partial: s.Partial})
		}
		return loaded{rows, nil}
	}
}

func (m *model) open(id, other string) tea.Cmd {
	m.goTo(busy)
	return func() tea.Msg {
		get := m.get
		r, err := get(id)
		if err != nil || other == "" {
			return opened{record: r, err: err}
		}
		a, err := get(other)
		return opened{a, &r, err}
	}
}

type exportOpened opened

func (m *model) openExport(id string) tea.Cmd {
	m.goTo(busy)
	return func() tea.Msg { r, err := m.get(id); return exportOpened{record: r, err: err} }
}

func (m *model) get(id string) (diagnostics.Session, error) {
	if m.opts.Demo {
		return m.demoSessions[id], nil
	}
	return m.store.Get(id)
}

func (m *model) savedResult() {
	m.mode = m.session.Mode
	m.plan = diagnostics.Plan{}
	m.pendingSurvey = diagnostics.Plan{}
	m.repeatSurvey = nil
	if m.session.ID != "" && m.session.ID == m.lastPlanID {
		m.plan = m.lastPlan
	} else if m.session.Demo && m.session.Mode == diagnostics.SurveyMode {
		m.plan = diagnostics.DemoSurveyPlan()
	}
	m.fromSaved = true
	m.goTo(result)
}

func (m *model) operation(next screen, notice string, f func() error) tea.Cmd {
	m.goTo(busy)
	return func() tea.Msg {
		err := f()
		if errors.Is(err, os.ErrExist) {
			err = errors.New("A report with that name already exists; it was not overwritten.")
		} else if err != nil {
			err = errors.New("Operation failed; check local permissions and available disk space.")
		}
		return done{next, notice, err}
	}
}

func (m *model) exportReport(format string) tea.Cmd {
	r, c, isComparison := m.session, m.diff, m.exportBack == comparison
	stem := "tracr-" + r.ID
	if isComparison {
		stem = "tracr-compare-" + c.Baseline + "-" + c.Comparison
	}
	ext := ".md"
	if format == "json" {
		ext = ".json"
	}
	path := filepath.Base(stem) + ext
	return m.operation(m.exportBack, "Exported "+path+" to the current directory.", func() error {
		return storage.WriteNew(path, func(w io.Writer) error {
			if isComparison {
				return reports.WriteComparison(w, c, format)
			}
			return reports.Write(w, r, format, false)
		})
	})
}

func (m *model) showError(message string, back screen, retry func() tea.Cmd) {
	m.goTo(failure)
	m.err, m.previous, m.retry = message, back, retry
}

func (m *model) saveSetting(value string) tea.Cmd {
	cfg := m.cfg
	n, numErr := strconv.Atoi(value)
	valid := true
	switch m.setting {
	case 0:
		if value != "" {
			_, err := diagnostics.ParseTarget(value)
			valid = err == nil
		}
		cfg.Target = value
	case 1:
		valid = numErr == nil && n >= 1 && n <= 30
		cfg.Timeout = n
	case 2:
		valid = value == "true" || value == "false"
		cfg.Raw = value == "true"
	case 3:
		valid = value == "grid" || value == "light" || value == "mono" || value == "auto"
		cfg.Theme = value
	case 4:
		valid = numErr == nil && n >= 0 && n <= 3650
		cfg.Retention = n
	}
	if !valid {
		m.notice = "Invalid value. See the allowed values above."
		return nil
	}
	if m.opts.Demo {
		m.cfg = cfg
		m.goTo(settings)
		return nil
	}
	m.goTo(busy)
	return func() tea.Msg { return settingsSaved{cfg, m.store.SetSettings(cfg)} }
}

type settingsSaved struct {
	cfg storage.Settings
	err error
}

func waitUpdate(ch <-chan update) tea.Cmd {
	return func() tea.Msg { return <-ch }
}

func (m *model) start() tea.Cmd {
	m.fromSaved = false
	if m.pendingSurvey.Mode == diagnostics.SurveyMode {
		m.plan, m.pendingSurvey = m.pendingSurvey, diagnostics.Plan{}
	}
	plan := m.plan
	cfg := m.cfg
	ctx, cancel := context.WithCancel(context.Background())
	m.cancel = cancel
	m.goTo(running)
	m.active = diagnostics.Probe{}
	if m.opts.Demo {
		s := diagnostics.Demo(0)
		if m.mode == modules[certModule] {
			s = diagnostics.Demo(3)
		} else if m.mode == diagnostics.SurveyMode {
			s = diagnostics.DemoSurvey(plan)
		}
		s.Mode = m.mode
		m.session = s
		m.goTo(result)
		cancel()
		m.cancel = nil
		return nil
	}
	s := diagnostics.NewSession(storage.ID(), plan, m.store.Secret)
	m.lastPlanID, m.lastPlan = s.ID, plan
	m.session = s
	ch := make(chan update, 128)
	m.runs = ch
	go func() {
		defer cancel()
		saveErr := m.store.Save(s, cfg.Raw)
		final := (diagnostics.Engine{}).Run(ctx, plan, s, func(e diagnostics.Event) {
			select {
			case ch <- update{event: &e}:
			case <-ctx.Done():
			}
		}, func(s diagnostics.Session) {
			if err := m.store.Save(s, cfg.Raw); err != nil {
				saveErr = err
			}
		})
		ch <- update{session: final, err: saveErr}
	}()
	return waitUpdate(ch)
}

func (m *model) fieldDescription() string {
	d := []string{"Default hostname or URL; leave blank to use " + defaultDestination + ". Stored locally as entered.", "1–30 seconds per stage.", "true or false; true retains sensitive network metadata in SQLite.", "grid, light, mono or auto.", "0–3650 days; 0 disables automatic deletion."}
	return d[m.setting]
}

func (m *model) title() string {
	switch m.page {
	case rename:
		if m.namingNetwork {
			return "TRACR / Name network"
		}
	case menu:
		return "TRACR"
	case target, scope, running, result:
		return "TRACR / " + m.mode
	case evidence:
		return fmt.Sprintf("TRACR / Evidence / %s", m.session.Probes[m.evidenceIndex].Stage)
	case edit:
		return "TRACR / Settings / " + settingNames[m.setting]
	}
	return "TRACR / " + string(m.page)
}
