// Package otelobserver engine observation hooks exporting spans and metrics
// through OpenTelemetry: health-transition counters (ADR-0137) plus fold and
// execute latency histograms for bus-free consumers.
//
// # Stable
//
// Part of the metaengine family — the cost-based storage planner and its
// engine backends. Promoted to Stable 2026-11-15 (owner ruling 2026-11-03):
// breaking changes now wait for the next major version; per-engine caveats
// are disclosed in the T27 evidence table (FEATURES.md, "Metaengine").
package otelobserver
