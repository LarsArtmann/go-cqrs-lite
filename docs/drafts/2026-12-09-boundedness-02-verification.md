> [!NOTE]
> This filing was drafted by GLM-5.4 via Crush from an AI-run investigation; the filing itself was ordered by the owner after the 2026-12-09 status report ("File GitHub issues for this all").
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[<date-time>]`

Five claims behind the boundedness proposal are unchecked, and no benchmark was run to show that the proposed signals separate the backends. This issue closes both gaps before any slice is built on them.

## Problem

| Claim                                                                  | State (2026-12-09, this host: AMD Ryzen AI MAX+ 395, `kernel.perf_event_paranoid` = 2)                                               |
| ---------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------ |
| `perf stat -M TopdownL1` separates "executing" from "stalled"          | Fails here: `Cannot find metric or group 'TopdownL1'`. The group is Intel-only; no AMD equivalent was searched (`perf list` not run) |
| `ru_maxrss` is KiB on Linux and bytes on darwin                        | Not verified from a source. `man 2 getrusage` prints nothing on this machine                                                         |
| PMU counters are usable here and on CI                                 | `perf stat -e cycles,instructions -- true` exited 0 here; the counts were not read. CI runner: unknown                               |
| syscalls per op, sys share and faults per op are stable enough to gate | Not measured. The latency medians are not stable under load; the existing noise gate exists for that reason                          |
| fsync waits are not attributed in `/proc/self/io`                      | Not tested. If true, a WAL SQLite write phase reports zero I/O bytes, and that is the phase where the verdict matters most           |

The host ran at load 85 on 32 cores during the analysis, so there is no capture of what the memory and the sqlite backend look like under these signals.

## Design

- [ ] Run `perf list` and one `perf stat` here; find the metric group that replaces TopdownL1 on AMD, or confirm that IPC plus cache-miss counters are the only option. Write the result into `docs/benchmarks/README.md`.
- [ ] Verify the `ru_maxrss` unit per platform from the getrusage(2) page or a 15-line Go program; the field name carries `Bytes` after conversion, with a build-tag test per platform.
- [ ] Run `perf stat -e cycles,instructions -- true` on a CI runner once; record whether slice 5 is viable there.
- [ ] In a quiet window (`nix run .#quiet-window-run`), run `cqrs-bench run --repeat 10` for memory and sqlite and read the cross-run CoV of syscalls per op, sys share and faults per op.
- [ ] Same window: one run per backend (memory, sqlite, pebble) with rusage, `/proc/self/io` and `/proc/pressure/*` captured before and after; record whether the backends separate.
- [ ] 20-line Go program: write a file, `fsync`, read `/proc/self/io` before and after; record what moved.

## To verify

- `docs/benchmarks/README.md` carries a host capability matrix in which every line is backed by a command that ran.
- The capture table shows at least two backends in different bound classes, or the proposal is wrong and the epic closes.

Part of #**EPIC**.

💘 Generated with Crush
