package main

import (
	"fmt"
	"path/filepath"

	"github.com/larsartmann/go-cqrs-lite/cmd/cqrs-lint/v4/pkg/analyzer"
)

// checkOwnerPolicy holds the merged lint configuration against the owner
// policy (ADR-0170): every ancestor config on its own, then the effective
// config (preset, local and ancestor disables plus the merged owner waivers).
// A violation is a hard error, like an invalid waiver: a config that turns
// off a locked rule must fail the gate in the CLI and the embedded path alike.
func checkOwnerPolicy(cfg *AppConfig) error {
	waivers, err := ancestorOwnerWaivers(cfg.Path)
	if err != nil {
		return err
	}

	policy := cfg.Policy
	policy.OwnerWaivers = append(append([]analyzer.OwnerWaiver{}, policy.OwnerWaivers...), waivers...)

	return checkEffectivePolicy(cfg, policy)
}

// checkEffectivePolicy runs the policy check over the configuration as it
// will lint.
func checkEffectivePolicy(cfg *AppConfig, policy analyzer.PolicySettings) error {
	return analyzer.ProjectConfig{
		Rules:     cfg.Rules,
		Scorecard: cfg.ScorecardSettings,
		Policy:    policy,
	}.CheckPolicy()
}

// ancestorOwnerWaivers checks every ancestor config against the owner policy
// and returns the owner waivers they grant, nearest ancestor first. An
// ancestor's waiver covers the disables that ancestor contributes to this
// run; the lint directory's own config is not an ancestor.
func ancestorOwnerWaivers(lintPath string) ([]analyzer.OwnerWaiver, error) {
	var waivers []analyzer.OwnerWaiver

	absPath, err := filepath.Abs(lintPath)
	if err != nil {
		return nil, fmt.Errorf("resolve lint path %s: %w", lintPath, err)
	}

	for cursor := filepath.Dir(absPath); ; {
		policy, found, err := analyzer.LoadProjectPolicy(cursor)
		if err != nil {
			return nil, fmt.Errorf("cqrs-lint: %w", err)
		}

		if found {
			waivers = append(waivers, policy.OwnerWaivers...)
		}

		parent := filepath.Dir(cursor)
		if parent == cursor {
			return waivers, nil
		}

		cursor = parent
	}
}
