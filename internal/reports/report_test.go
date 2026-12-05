package reports

import (
	"bytes"
	"strings"
	"testing"

	"github.com/Jamels/tracr/internal/diagnostics"
)

func TestDefaultExportsRejectIdentifierAndMarkup(t *testing.T) {
	s := diagnostics.Demo(1)
	s.Demo = false
	s.Label = "private name"
	s.Targets = []string{"https://private.internal"}
	s.ComparableKey = "private-comparison-key"
	s.Probes[0].Detail = "10.10.0.1"
	s.Probes[2].Chain[0].Subject = "private certificate"
	for _, format := range []string{"json", "markdown"} {
		var out bytes.Buffer
		if err := Write(&out, s, format, false); err != nil {
			t.Fatal(err)
		}
		for _, secret := range []string{"private", "10.10.0.1", "service.example", "\x1b"} {
			if strings.Contains(out.String(), secret) {
				t.Errorf("%s leaked %q", format, secret)
			}
		}
		if !strings.Contains(out.String(), "DENIED 403") {
			if format == "markdown" {
				t.Fatal(out.String())
			}
		}
	}
	tainted := "x\x1b[31m<img src=x> ![img](https://test)\n# Title"
	text := MarkdownText(tainted)
	if strings.ContainsAny(text, "\x1b\n") || strings.Contains(text, "<img") && !strings.Contains(text, "\\<img") ||
		!strings.Contains(text, "\\!\\[img\\]") {
		t.Fatal(text)
	}
}

func TestCompareNegotiatedTLSVersion(t *testing.T) {
	a, b := diagnostics.Demo(0), diagnostics.Demo(0)
	a.Probes[2].TLSVersion = "TLS 1.2"
	b.Probes[2].TLSVersion = "TLS 1.3"
	diff := Compare(a, b)
	if len(diff.Changed) != 1 || !strings.Contains(diff.Changed[0].Baseline, "TLS 1.2") ||
		!strings.Contains(diff.Changed[0].Comparison, "TLS 1.3") {
		t.Fatalf("negotiated version change not reported: %+v", diff)
	}
}

func TestComparisonCompatibilityAndScope(t *testing.T) {
	a, b := diagnostics.Demo(0), diagnostics.Demo(1)
	diff := Compare(a, b)
	if diff.Count != 4 || len(diff.Changed) != 1 || !strings.Contains(diff.Changed[0].Comparison, "403") {
		t.Fatalf("%+v", diff)
	}
	b.Routes[0] = "Different route"
	diff = Compare(a, b)
	if diff.Count != 0 || len(diff.Incomparable) == 0 {
		t.Fatalf("%+v", diff)
	}
	b = diagnostics.Demo(3)
	b.Probes[2].Chain[0].Fingerprint = "Changed fingerprint"
	diff = Compare(a, b)
	var out bytes.Buffer
	if err := WriteComparison(&out, diff, "markdown"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "does not establish interception") {
		t.Fatal(out.String())
	}
	for i, f := range b.Findings {
		if f.Probe < 0 || f.Probe >= len(b.Probes) {
			t.Errorf("finding %d lacks an evidence reference", i)
		}
	}
}
