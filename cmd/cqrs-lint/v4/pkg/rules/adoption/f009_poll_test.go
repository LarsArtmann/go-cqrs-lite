package adoption_test

import (
	"testing"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/rules/adoption"
	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/ruletest"
)

// A time.After used only as the timeout arm of a select inside a poll loop
// bounds the wait, it schedules nothing durable, so F009 must stay silent.
// Regression pin for issue #177.
func TestF009_BoundedPollTimeoutArmDoesNotFire(t *testing.T) {
	t.Parallel()

	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"main.go": `package main

import "time"

func poll(ready chan struct{}) bool {
	for {
		select {
		case <-ready:
			return true
		case <-time.After(50e9):
			return false
		}
	}
}
`,
	})
	ctx.FeatureProfile.HasServer = true

	findings := ruletest.RunDetector(t, adoption.NewF009Detector(ctx))
	ruletest.AssertRule(t, findings, "F009", 0)
}

func TestF009_AfterFuncStillFires(t *testing.T) {
	t.Parallel()

	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"main.go": `package main

import "time"

func later() {
	time.AfterFunc(30e9, func() {
		dispatch("order.cancel")
	})
}
`,
	})
	ctx.FeatureProfile.HasServer = true

	findings := ruletest.RunDetector(t, adoption.NewF009Detector(ctx))
	ruletest.AssertRule(t, findings, "F009", 1)
}

func TestF009_TimeAfterOutsideSelectPollStillFires(t *testing.T) {
	t.Parallel()

	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"main.go": `package main

import "time"

func wait(d time.Duration) {
	<-time.After(d)
}
`,
	})
	ctx.FeatureProfile.HasServer = true

	findings := ruletest.RunDetector(t, adoption.NewF009Detector(ctx))
	ruletest.AssertRule(t, findings, "F009", 1)
}

// A time.After assigned to a variable outside a select keeps the timer in
// play, so F009 still recommends the scheduling module for it.
func TestF009_AssignedTimeAfterStillFires(t *testing.T) {
	t.Parallel()

	ctx := analyzer.BuildContextFromSource(t, map[string]string{
		"main.go": `package main

import "time"

func wait(d time.Duration) {
	timer := time.After(d)
	<-timer
}
`,
	})
	ctx.FeatureProfile.HasServer = true

	findings := ruletest.RunDetector(t, adoption.NewF009Detector(ctx))
	ruletest.AssertRule(t, findings, "F009", 1)
}
