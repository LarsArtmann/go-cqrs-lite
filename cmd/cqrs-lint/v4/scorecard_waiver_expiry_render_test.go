package main

import (
	"encoding/json/v2"
	"strings"
	"testing"

	output "github.com/larsartmann/go-output"
)

// TestRenderScorecard_ExpiredSection pins the text render: the EXPIRED
// section shows the fields a WAIVED row shows (module, category, status,
// evidence), the banner counts the expired waivers, and no WAIVED section
// or waived banner appears for them.
func TestRenderScorecard_ExpiredSection(t *testing.T) {
	t.Parallel()

	result := computeWithWaiverAt(t, expiringGraphWaiver(scorecardWaiverYesterday), scorecardWaiverNow())
	text := renderScorecardText(result, output.ColorModeNever)

	for _, want := range []string{
		"EXPIRED (",
		"(1 waivers expired, see EXPIRED)",
		"Graph",
		"missing",
		"expired on 2026-02-28",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("text render missing %q:\n%s", want, text)
		}
	}
	for _, unwanted := range []string{"WAIVED (", "modules waived"} {
		if strings.Contains(text, unwanted) {
			t.Errorf("text render must not contain %q:\n%s", unwanted, text)
		}
	}

	if md := renderScorecardMarkdown(result); !strings.Contains(md, "### Expired waivers (1)") ||
		!strings.Contains(md, "expired on 2026-02-28") {
		t.Errorf("markdown render must list the expired waiver:\n%s", md)
	}
}

// TestRenderScorecard_ExpiredWaiversAreAdditiveInJSON pins the machine
// surface: expired_waivers sits beside the waived list with key, reason,
// trigger, reviewed and until, the row is not waived, and the missing row
// is back in missing.
func TestRenderScorecard_ExpiredWaiversAreAdditiveInJSON(t *testing.T) {
	t.Parallel()

	result := computeWithWaiverAt(t, expiringGraphWaiver(scorecardWaiverYesterday), scorecardWaiverNow())
	rendered, err := renderScorecardJSON(result)
	if err != nil {
		t.Fatal(err)
	}

	var doc struct {
		Waived         []ScorecardModule        `json:"waived"`
		Missing        []ScorecardModule        `json:"missing"`
		ExpiredWaivers []ScorecardExpiredWaiver `json:"expired_waivers"`
		Summary        ScorecardSummary         `json:"summary"`
	}
	if err := json.Unmarshal([]byte(rendered), &doc); err != nil {
		t.Fatalf("scorecard JSON must parse: %v\n%s", err, rendered)
	}
	if len(doc.Waived) != 0 || doc.Summary.WaivedCount != 0 {
		t.Errorf("nothing may be waived, got %+v", doc)
	}
	if keys := moduleKeys(doc.Missing); !containsKey(keys, "graph") {
		t.Errorf("graph must be back in missing, got %v", keys)
	}
	if len(doc.ExpiredWaivers) != 1 {
		t.Fatalf("expired_waivers = %+v, want the graph waiver:\n%s", doc.ExpiredWaivers, rendered)
	}

	expired := doc.ExpiredWaivers[0]
	if expired.Key != "graph" || expired.Status != "missing" || expired.Waived ||
		expired.Reason == "" || expired.Trigger == "" ||
		expired.Reviewed != "2026-01-15" || expired.Until != scorecardWaiverYesterday {
		t.Errorf("expired waiver = %+v, want key, reason, trigger, reviewed, until and waived false", expired)
	}
	for _, want := range []string{`"expired_waivers"`, `"reviewed":"2026-01-15"`, `"waived":false`} {
		if !strings.Contains(rendered, want) {
			t.Errorf("JSON must contain %s:\n%s", want, rendered)
		}
	}
}

// TestRenderScorecard_ExpiredWaiversAreAdditiveInSARIF pins the SARIF
// surface: run.properties carries the expired waivers beside waivedCount,
// and the module is a plain missing-module result again.
func TestRenderScorecard_ExpiredWaiversAreAdditiveInSARIF(t *testing.T) {
	t.Parallel()

	result := computeWithWaiverAt(t, expiringGraphWaiver(scorecardWaiverYesterday), scorecardWaiverNow())
	rendered, err := renderScorecardSARIF(result)
	if err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{
		`"expiredCount":1`,
		`"expiredWaivers":[{"key":"graph"`,
		`"reason":"no traversal-heavy read models in this domain"`,
		`"trigger":"variable-depth queries appear"`,
		`"reviewed":"2026-01-15"`,
		`"until":"2026-02-28"`,
		`"ruleId":"scorecard/missing-module"`,
	} {
		if !strings.Contains(rendered, want) {
			t.Errorf("SARIF must contain %s:\n%s", want, rendered)
		}
	}
}
