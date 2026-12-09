> [!NOTE]
> This filing was drafted by GLM-5.4 via Crush from an AI-run investigation; the filing itself was ordered by the owner after the 2026-12-09 status report ("File GitHub issues for this all").
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[<date-time>]`

Three decisions block the boundedness work. Each was looked up in AGENTS.md, FEATURES.md and the gate script; none is written down anywhere.

## Decisions

1. **Where does the verdict live?** `Result.Usage` and `Classify` as exported, api-stability-tracked benchkit API on the v4 train now, or a report-layer and CLI derivation until v5? Found: FEATURES marks benchkit EXPERIMENTAL while it is a tagged module, and AGENTS.md contract 5 requires an api golden regen for any surface change. Not found: whether benchkit v4 may grow surface.
2. **Is PMU-level classification wanted?** Memory-stall and cache-miss data cost a `perf` re-exec plus quiet-window calibration on this machine. Found: basic counters open here (`kernel.perf_event_paranoid` = 2), TopdownL1 is absent on this AMD host, CI access is unknown. The alternative is CPU versus off-CPU versus memory-pressure only.
3. **Agent behavior, to become one AGENTS.md sentence once answered:** for "Can we improve X?" prompts, implement the safe first slice immediately, or stop at a proposal? The global rule says "explain first, don't auto-implement" for approach questions and "Responding with only a plan ... is failure" for tasks. Both fit the prompt.

## To verify

- [ ] Question 1 answered; the rusage slice issue names the chosen home.
- [ ] Question 2 answered; the PMU slice issue is kept or closed as not planned.
- [ ] Question 3 answered; the sentence is in AGENTS.md.

Part of #**EPIC**.

💘 Generated with Crush
