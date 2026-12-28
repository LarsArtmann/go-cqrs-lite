# cqrs-lint semantic rules: fleet noise read (2026-12-21 to 2026-12-25)

Evidence for plan `docs/planning/2026-12-21_01-45_SUPERB-cqrs-lint-learns-cqrs-es-semantics-replay-idempotent-folds-journal-truth-guards-process-boundary-read-ordering-pareto-plan.md`, task L13: how many findings the seven new rules of the linter produce on the fleet, which of them were false positives, what was fixed, and what every repository will see after the release of `cmd/cqrs-lint/v4.23.0`.

## Method

- **Repositories:** the 33 directories under `~/projects/` that hold a `.cqrs-lint.json` (the list of the fleet census intersected with the configured repositories). Two of them are not consumers: `go-cqrs-lite-issues` is a frozen snapshot of this repository and `cqrs-htmx-w3` is a worktree.
- **Two builds:** `before` is the build of 2026-12-22 (C045 and the first E024, old scanner), `after` is the release build of 2026-12-25.
- **Command per repository:** `cqrs-lint . --only C045,E024,E025,E026,P016,F031,C046,E006,E018,C040,E004,C038 --min-confidence low --color never`, run inside the repository with its own config, one Go process at a time. Rule F034 was measured separately on the five main repositories.
- **Five reads:** the first triage, one read per precision round, and the release read. Raw outputs of the release read are under `~/.cache/cqrs-lint-fleet/read-5/` (not committed).
- **Triage:** every finding of a new rule was read at its site and classed as a real gap or a false positive. A false-positive class was fixed in the detector or the scanner, never waived, and each fix carries a test that failed before it.

One reading failed: the `before` run on crm hit the 10 minute limit under a load average above 30, so its `before` numbers come from the read of 2026-12-24 (same build).

## Findings per repository and rule (release read)

Empty cells are zero. The four rules at the right (E006, E018, C040, C038) and E004 existed before; their counts moved because the scanner now resolves more event types.

| Repository (HEAD)                 | C045 | E024 | E025 | E026 | P016 | F031 | C046 | F034 | E006 (info) | E018 | E004 (info) | C038 | C040 |
| --------------------------------- | ---- | ---- | ---- | ---- | ---- | ---- | ---- | ---- | ----------- | ---- | ----------- | ---- | ---- |
| crm (`0dfc4da4`)                  | 0    | 20   | 0    | 5    | 0    | 0    | 0    | 0    | 0           | 1    | 0           | 0    | 0    |
| browser-history (`dea9113a`)      | 0    | 0    | 0    | 2    | 0    | 0    | 0    | 0    | 0           | 0    | 9           | 0    | 0    |
| storbi (`b7687afa`)               | 0    | 0    | 0    | 0    | 0    | 0    | 0    | 0    | 0           | 0    | 0           | 0    | 0    |
| go-credentials-store (`f7e8fecd`) | 0    | 0    | 0    | 0    | 0    | 0    | 0    | 0    | 8           | 0    | 8           | 0    | 0    |
| nsfw-classifier (`5dba5126`)      | 1    | 0    | 0    | 0    | 0    | 0    | 0    | 0    | 0           | 0    | 0           | 0    | 0    |
| PapDashboard (`89a1a4e4`)         | 1    | 0    | 0    | 0    | 0    | 0    | 0    | 0    | 0           | 0    | 0           | 0    | 0    |
| go-cqrs-lite (`c80a0c237`)        | 0    | 0    | 0    | 2    | 0    | 0    | 0    | 0    | 12          | 0    | 39          | 0    | 0    |
| go-cqrs-lite-issues (snapshot)    | 7    | 0    | 0    | 2    | 0    | 0    | 0    |      | 12          | 2    | 39          | 1    | 0    |
| 25 other repositories             | 0    | 0    | 0    | 0    | 0    | 0    | 0    |      | 0           | 0    | 0           | 0    | 0    |

Fleet totals, `before` to `after`:

| Rule | Before | After | Severity |
| ---- | ------ | ----- | -------- |
| C045 | 9      | 9     | warning  |
| E024 | 67     | 20    | warning  |
| E025 |        | 0     | warning  |
| E026 |        | 11    | warning  |
| P016 |        | 0     | warning  |
| F031 | 0      | 0     | warning  |
| C046 |        | 0     | warning  |
| F034 |        | 0     | info     |
| E006 | 28     | 32    | info     |
| E018 | 0      | 3     | warning  |
| C040 | 0      | 0     | error    |
| C038 | 0      | 1     | error    |
| E004 | 37     | 95    | info     |

## Verdict per new rule (plan L13.7)

The plan's rule: above 20 percent false positives a rule ships at `info` or is pulled.

| Rule                                 | Findings on live consumers                                                                                                | False positives left              | Fixed false-positive classes                                                                                                                            | Decision           |
| ------------------------------------ | ------------------------------------------------------------------------------------------------------------------------- | --------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------ |
| C045 `non-idempotent-fold`           | 2 (nsfw-classifier `internal/history/domain_projections.go:93`, PapDashboard `internal/systemroot/auditrun_folds.go:176`) | 0                                 | none found                                                                                                                                              | ships as `warning` |
| E024 `write-guard-reads-projection`  | 20 (crm)                                                                                                                  | 0 confirmed; owner triage pending | accessor resolution by name only (crm 67 to 21), a type conversion read as a method call (1)                                                            | ships as `warning` |
| E025 `whole-state-command-from-read` | 0                                                                                                                         | 0                                 | guard reads and one-field copies counted as snapshots (crm 108 to 0)                                                                                    | ships as `warning` |
| E026 `process-in-delivery-layer`     | 9 (crm 5, browser-history 2, taskmanager example 2)                                                                       | 0 known                           | sibling branches (2), query dispatches (storbi 3), a dispatch counted once per call of its receiver chain (go-credentials-store 7)                      | ships as `warning` |
| P016 `limit-without-order`           | 0                                                                                                                         | 0                                 | none found                                                                                                                                              | ships as `warning` |
| F031 (extension)                     | 0                                                                                                                         | 0                                 | none found                                                                                                                                              | unchanged          |
| C046 `memory-only-replay-guard`      | 0                                                                                                                         | 0                                 | a static allow-list read as a guard (browser-history 1)                                                                                                 | ships as `warning` |
| F034 `declared-sort-never-applied`   | 0                                                                                                                         | 0                                 | options spread from a local slice (taskmanager 1), an `append` call as the option carrier (crm 2), options passed through a helper parameter (storbi 1) | ships as `info`    |

Every new rule is at or below 20 percent false positives after the fixes, so none is demoted or pulled (owner decision D54 stays open: severity `warning`, nothing locked).

## The false-positive classes and their fixes

| Class                                   | Found on                         | Root cause                                                                    | Fix                                                                              | Tests                              |
| --------------------------------------- | -------------------------------- | ----------------------------------------------------------------------------- | -------------------------------------------------------------------------------- | ---------------------------------- |
| E024 read an accessor by bare name      | crm                              | a parser's method `Verdict` matched the accessor `Verdict` of another type    | accessors keyed by package, receiver type and name (`lintutil/writepath_key.go`) | `writepath_*_test.go`              |
| E024 read a type conversion as a call   | crm `internal/httpapi/import.go` | `Verdict("")` is a conversion, not a method call                              | conversions and builtins record no edge (`callRef.notFunc`)                      | `writepath_conversion_test.go`     |
| E025 counted a guard read               | crm                              | a read that guards was also read as a snapshot                                | E025 skips reads E024 reports; fewer than two copied fields is not a finding     | `e025_test.go`                     |
| E026 counted query dispatches           | storbi                           | `Dispatch` on a query dispatcher was a dispatch site                          | query dispatchers are excluded (`lintutil/writepath_query.go`)                   | `writepath_query_dispatch_test.go` |
| E026 counted sibling branches           | browser-history                  | three single-command `if` branches summed to a process                        | dispatches are counted along one execution path (`e026_path.go`)                 | `e026_test.go`                     |
| E026 counted one site three times       | go-credentials-store             | the three calls of `sys.CommandDispatcher().Dispatch(...)` share one position | sites keyed by position and callee                                               | `e026_chain_test.go`               |
| C046 read an allow-list as a guard      | browser-history                  | a static map that is only read                                                | the set must be written somewhere in the module                                  | `c046_*_test.go`                   |
| F034 read a spread as unknown           | taskmanager                      | options built in a local slice and spread                                     | the local's composite literal and `append` chains resolve                        | `scanner_pushdown_reads_test.go`   |
| F034 read an `append` call as unknown   | crm                              | `ordered := append([]T{OrderBy(...)}, opts...)`                               | an `append` call is a container of options                                       | `scanner_pushdown_reads_test.go`   |
| F034 read a helper parameter as unknown | storbi                           | the read sits in a helper that takes the options as a parameter               | the helper's call sites are replayed                                             | `scanner_pushdown_param_test.go`   |

## What the scanner now resolves (effect on the older rules)

The scanner changes widen E004, E006, E018, C038 and C040 fleet-wide, because emissions that were invisible are now analyzed:

- **Conversion-form constants** (`const Created = event.Type("user.created")`) and their aliases resolve: E004 and E006 report more in projects that use the form. The new E004 and E006 findings are all `info` coaching (events not in a catalog, events without any fold).
- **Fold arms of `metaengine.Query` declarations** count as handlers (E006, C038) and as subscriptions (E018). A dead arm is reported once, by E018; C040 never reports an arm.
- **Struct-sample arms** (`metaengine.OnRecord(TaskDone{}, ...)`, the samples of `metaengine.AutoCRUDByConvention`) are handlers of the event type that equals the type name; E018 ignores them.
- **A type the domain registers with `system.SchemaEvent`** is provided for E018.
- **A declaration with an unnamed result type** (a map, a slice) is registered like a named one.
- **Emit helpers written as methods** resolve at their call sites.

The three remaining E018 findings: crm folds `command.rejected`, which the library's command lifecycle emits from inside the dependency, so nothing in crm's source emits it (the exemption is a catalog declaration or an inline ignore); the two others sit in the frozen snapshot.

## Expected findings per repository after the release

What a `cqrs-lint .` run at `warning` and above reports new, for the release note:

- **crm:** E024 x20 (`internal/httpapi` 8, `internal/machineapi` 12: existence and uniqueness checks on projection accessors before a dispatch), E026 x5 (`enrichImportedContact`, `createContact`, `taskCreate`, `twentyCompanyCreate`, `contactEmailVerification`), E018 x1 (`internal/app/commandaudit.go:415`, `command.rejected`, emitted by the library). Owner triage is plan task L16.
- **browser-history:** E026 x2 (`api/ingest.go:192` `ingestHandler`, `api/privacy.go:180` `handlePrivacyDelete`).
- **nsfw-classifier:** C045 x1 (`internal/history/domain_projections.go:93`).
- **PapDashboard:** C045 x1 (`internal/systemroot/auditrun_folds.go:176`).
- **go-credentials-store:** nothing at `warning`; `info`: E004 x8 and E006 x8 (eight `credential.*` events, no catalog, no projection).
- **go-cqrs-lite:** E026 x2 in `example/taskmanager/http.go` (`handleTaskSubresource`, `handlePatchTask`); `info`: E004 x39 and E006 x12 in the examples and the test-support packages.
- **All other repositories:** nothing new.

## Residual limits (recorded in `TODO_LIST.md`, harvest of 2026-12-23, rows sl1 to sl8)

- An emission hidden behind a helper that takes the event type as a variable stays invisible.
- An event type emitted inside a dependency is not known to the consumer's scan (crm's `command.rejected`).
- Write paths: a read value routed through an intermediate local before it lands in a command literal is not tracked; wrappers are followed within the caller's package only.
- F031 scans only projects that import metaengine.
- Options passed through a chain of two helpers or through a variadic parameter stay unknown to F034.
- Function helpers are matched by bare name across packages; methods by receiver type and name.

## Reproduce

```bash
source scripts/go-env.sh && cd cmd/cqrs-lint/v4 && GOWORK=off go build -o ~/.cache/cqrs-lint-fleet/cqrs-lint-head .
cd ~/projects/<repo> && ~/.cache/cqrs-lint-fleet/cqrs-lint-head . --only C045,E024,E025,E026,P016,F031,C046,F034 --min-confidence low --color never
```

## v4.24.0 read (2026-12-28)

The second release of the plan adds two architecture rules (E027 and E028), the return-aware E026 and the declared dispatch seam of B032. Their fleet read:

- **Scope:** 222 repositories under `~/projects/` with a `go.mod` (templates and frozen snapshots included). 195 were linted with `--only E026,E027,E028`. The other 27 are not read: 16 stop at `cqrs_lint.policy_check_violations` before any rule runs, because their config disables a locked rule of the owner policy without a waiver (among them go-appkit, go-taskqueue and cqrs-htmx), and 11 do not load (a package that does not compile, among them templates and forks).
- **Three reads:** the first over all 222 repositories (`read-v424/`), the second over the 13 repositories with a finding before the tightenings (`read-v424b/`), the third over the seven the second read changed (`read-v424c/`). Raw outputs are under `~/.cache/cqrs-lint-fleet/` (not committed).
- **Triage:** every finding was read at its site and classed by the rule's question (does the code own what the rule protects?). A false-positive class was fixed in the detector with a test that failed first, never waived.

### Findings per repository (final read)

Empty cells are zero. `True` and `False` count the findings of the three rules on that repository.

| Repository                | E026 | E027   | E028             | True | False | Site and verdict                                                                                                                                                     |
| ------------------------- | ---- | ------ | ---------------- | ---- | ----- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| crm                       |      |        |                  |      |       | clean                                                                                                                                                                |
| browser-history           | 2    |        |                  | 2    |       | a handler runs two processes (known since v4.23.0)                                                                                                                   |
| go-cqrs-lite              | 1    |        | 0 (3 suppressed) | 4    |       | the taskmanager example (E026); the doc server imports the event catalog exporter, which also holds a static server (E028, frozen v4 surface, ignored inline)        |
| dnsblockd                 |      | 12     |                  | 12   |       | `internal/journal/reader.go`: a read-only reader with its own SQL over `meta_stream_log`; the package carries `//cqrs-lint:ignore-start(E023)` for the same decision |
| PapDashboard              |      | 13     |                  | 13   |       | `internal/systemroot`: indexes on `meta_planned_*` tables and a retention `DELETE FROM meta_planned_auditruns`                                                       |
| timesheets                |      | 2      |                  | 2    |       | `migrate_maintenance.go`: `DELETE FROM meta_map` in a checkpoint and a projection reset                                                                              |
| media-atlas               |      | 1      |                  | 1    |       | a schema probe on `meta_stream_log`                                                                                                                                  |
| testing                   |      |        | 1                | 1    |       | `internal/handlers/web_handler.go` imports `internal/identity`, which owns the token handlers (`APITokenHandler.Create`, `Revoke`)                                   |
| four frozen crm snapshots |      | 7 each |                  | 28   |       | stale copies of code the live repository no longer has                                                                                                               |
| 187 other repositories    |      |        |                  |      |       | no finding                                                                                                                                                           |

Totals: E026 2 true and 0 false on live repositories (plus 1 in this repository); E027 28 true and 0 false on 5 repositories (plus 28 in the snapshots); E028 1 true and 0 false (plus 3 in this repository). No rule is above the 20 percent line of plan L13.7.

### The false-positive classes and their fixes

| Rule | First read on live code               | False class                                                                                                                       | Fix                                                                                                                                            | Final read       |
| ---- | ------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------- | ---------------- |
| E027 | 28 true, 1 false (6 repositories)     | a command's help text quoting the SQL it replaces (file-and-image-renamer, `cmd/file-renamer/rebuild_projection.go`)              | a string literal in a documentation position is exempt: a call argument or an assignment to a name like `Long`, `Description`, `Help`, `Usage` | 28 true, 0 false |
| E028 | 4 true, 4 false (5 repositories)      | a package whose functions only read a request (timesheets `server/ui`); an auth middleware package (pbx-lens `internal/identity`) | a package is an adapter only when a declared function holds both handler parameters; a subpackage of the importer is the same adapter          | 4 true, 0 false  |
| E028 | 4 true, 1 false (trial, 1 repository) | a handler-factory signal (a function that returns `http.Handler`) counted webphone's composition root (`internal/app/app.go:52`)  | the signal is removed: it found no true positive on the fleet; a package whose handlers exist only behind such a constructor is not seen       | 4 true, 0 false  |

### B032 with a declared dispatch seam (crm)

crm declares `internal/app.System.Dispatch` as its seam (`rules.dispatch-seam`). Findings of B032, one step at a time: 104 without the key, 72 with the seam alone, 22 after the wrapper hop and the carrier fix, 18 with sealed packages, 9 final. Seven of the nine sit in three packages that stay unsealed because 19 wrapper chains of three levels (`internal/app`, `internal/machineapi`, `internal/gcontacts`) are longer than the detector follows. The nine sites are listed in `TODO_LIST.md` (row sl9), together with the instruction that waits for crm's installed linter binary.

### Candidates dropped by measurement

| Candidate                                                | Measured                                           | Verdict                                                                                                                            |
| -------------------------------------------------------- | -------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------- |
| C047 fold-aliasing (a fold reading its own output alias) | 14 findings on 17 repositories, 0 true             | removed before the release; `IMPROVEMENT_IDEAS.md` 212                                                                             |
| D020 edge-only-invariant-validation                      | 7 candidates on 8 repositories, 0 true             | not built; `IMPROVEMENT_IDEAS.md` 219                                                                                              |
| D021 stale-doc-counts                                    | 795 claims, 7 percent comparable, 25 percent stale | not built as a rule; this repository's `check-canonical-facts.sh` got the module-count pattern instead; `IMPROVEMENT_IDEAS.md` 218 |

### Residual limits

- 16 repositories are not read until their config passes the owner policy, and 11 do not load.
- E027 skips packages without a go-cqrs-lite import and any package the loader cannot load.
- E028 does not see handlers that exist only as function literals or behind a constructor that returns a handler; a composition root that mounts the server package is then silent, and so is a package whose handlers are all built that way.
- B032 with a seam: chains of three levels or more do not count, a builder call around the command, a command bound to a second variable and an envelope reassigned in an `if` are not followed; a command built in a sealed package and dispatched elsewhere is not seen; the doctor still counts wrapper-mediated sites as bypass.
- An event type emitted inside a dependency is not known to the consumer's scan.

### Reproduce the v4.24.0 read

```bash
source scripts/go-env.sh && cd cmd/cqrs-lint/v4 && GOWORK=off go build -o ~/.cache/cqrs-lint-fleet/cqrs-lint-head .
cd ~/projects/<repo> && ~/.cache/cqrs-lint-fleet/cqrs-lint-head . --only E026,E027,E028 --min-confidence low --color never
```
