package main

import (
	"fmt"
	"strings"
	"time"

	output "github.com/larsartmann/go-output"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

// expiredSectionTitle heads the EXPIRED section of the text scorecard.
const expiredSectionTitle = "EXPIRED (recorded waivers past their until date: renew with a new reviewed date or remove)"

// splitExpiredWaivers partitions waivers by their until date against now:
// the live ones still waive, the expired ones waive nothing.
func splitExpiredWaivers(
	waivers []analyzer.ScorecardWaiver,
	now time.Time,
) (live, expired []analyzer.ScorecardWaiver) {
	for _, w := range waivers {
		if w.ExpiredAt(now) {
			expired = append(expired, w)

			continue
		}
		live = append(live, w)
	}

	return live, expired
}

// listExpiredWaivers records each expired waiver on the result with the row
// it names. The row itself is left alone: it already sits in its real
// partition, because only live waivers move rows to WAIVED.
func listExpiredWaivers(
	result *ScorecardResult,
	expired []analyzer.ScorecardWaiver,
	fp analyzer.FeatureProfile,
) {
	for _, w := range expired {
		record := expiredWaiverRow(result, w)
		record.Evidence = expiredWaiverEvidence(w, fp)
		result.ExpiredWaivers = append(result.ExpiredWaivers, record)
	}
}

// expiredWaiverRow builds the record of w from the row it names, wherever
// the scorecard put it (used, missing or n/a).
func expiredWaiverRow(result *ScorecardResult, w analyzer.ScorecardWaiver) ScorecardExpiredWaiver {
	record := ScorecardExpiredWaiver{
		Key:      w.Key,
		Reason:   w.Reason,
		Trigger:  w.Trigger,
		Reviewed: w.Reviewed,
		Until:    w.Until,
	}
	partitions := [][]ScorecardModule{result.Used, result.Missing, result.Irrelevant}
	for _, partition := range partitions {
		if row, ok := moduleRow(partition, w.Key); ok {
			record.DisplayName, record.Category, record.Status = row.DisplayName, row.Category, row.Status

			break
		}
	}

	return record
}

// moduleRow finds the row with key in one partition.
func moduleRow(rows []ScorecardModule, key string) (ScorecardModule, bool) {
	for _, row := range rows {
		if row.Key == key {
			return row, true
		}
	}

	return ScorecardModule{}, false
}

// expiredWaiverEvidence renders the recorded reason with its revisit
// trigger the way a WAIVED row shows it, then the expiry with the way out.
func expiredWaiverEvidence(w analyzer.ScorecardWaiver, fp analyzer.FeatureProfile) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s; expired on %s", waiverEvidence(w, fp), w.Until)
	if w.Reviewed != "" {
		fmt.Fprintf(&b, " (reviewed %s)", w.Reviewed)
	}
	b.WriteString(": renew it with a new reviewed date or remove it")

	return b.String()
}

// expiredModuleRows projects the expired waivers onto the columns a WAIVED
// row shows (module, category, status, evidence), for the shared section
// renderer.
func expiredModuleRows(expired []ScorecardExpiredWaiver) []ScorecardModule {
	rows := make([]ScorecardModule, 0, len(expired))
	for _, e := range expired {
		rows = append(rows, ScorecardModule{
			Key:         e.Key,
			DisplayName: e.DisplayName,
			Category:    e.Category,
			Status:      e.Status,
			Evidence:    e.Evidence,
		})
	}

	return rows
}

// writeExpiredBanner renders the summary line that counts the expired
// waivers and points at the EXPIRED section. Nothing is written when there
// are none.
func writeExpiredBanner(b *strings.Builder, result ScorecardResult) {
	if len(result.ExpiredWaivers) == 0 {
		return
	}

	fmt.Fprintf(b, "  (%d waivers expired, see EXPIRED)\n", len(result.ExpiredWaivers))
}

// writeExpiredSection renders the EXPIRED section of the text scorecard.
// Empty sections are skipped.
func writeExpiredSection(b *strings.Builder, result ScorecardResult, colorMode output.ColorMode) {
	writeModuleSection(b, expiredSectionTitle, expiredModuleRows(result.ExpiredWaivers), colorMode)
}

// writeExpiredMarkdown renders the expired waivers of the markdown
// scorecard. Nothing is written when there are none.
func writeExpiredMarkdown(b *strings.Builder, result ScorecardResult) {
	if len(result.ExpiredWaivers) == 0 {
		return
	}

	fmt.Fprintf(b, "\n### Expired waivers (%d): past their until date\n\n", len(result.ExpiredWaivers))
	b.WriteString("| Module | Status | Until | Reason / revisit trigger |\n")
	b.WriteString("|--------|--------|-------|--------------------------|\n")
	for _, e := range result.ExpiredWaivers {
		fmt.Fprintf(b, "| %s | %s | %s | %s |\n", e.DisplayName, e.Status, e.Until, e.Evidence)
	}
}
