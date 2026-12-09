> [!NOTE]
> This filing was drafted by GLM-5.4 via Crush from an AI-run investigation; the filing itself was ordered by the owner after the 2026-12-09 status report ("File GitHub issues for this all").
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[<date-time>]`

A run that spends its wall time off-CPU looks the same whether it waits on `fsync`, on a mutex or on a channel. Two Linux files separate the cases: `/proc/self/io` for syscall volume and `/proc/pressure/*` for time stalled on cpu, memory and io. benchkit reads neither.

## Problem

- `rg '/proc/self' benchkit/v4` matches two comment lines about the old `/proc/self/stat` reader and no code (`benchkit/v4/cpu_unix.go:10`, `benchkit/README.md:281`).
- `/proc/self/io` exists here with `rchar wchar syscr syscw read_bytes write_bytes cancelled_write_bytes` (`cat /proc/self/io`, 2026-12-09).
- `/proc/pressure` exists here with `cpu io irq memory` (`ls /proc/pressure`). File format from the kernel docs, not read here: `some avg10= avg60= avg300= total=` and a `full` line.
- `Disk.WriteAmplification` (`benchkit/v4/result.go:313`) is a file-size ratio: database bytes over logical event bytes. It is not measured write traffic.

Known hole (untested): fsync and fdatasync wait time is not attributed in `/proc/self/io`; dirty pages are counted when written. A WAL SQLite write phase can report few I/O bytes while spending most of its time in `fsync`. For that phase the sys share and the switch counts from slice 1 are the signal, not the byte counts.

## Design

- [ ] `io_linux.go` and `io_other.go`, build-tagged like `env_linux.go`: read `/proc/self/io` before and after the run.
- [ ] Derive read syscalls per op, write syscalls per op, write bytes per op. The last gets its own name, distinct from `WriteAmplification`.
- [ ] `pressure_linux.go`: total-stall deltas for cpu, memory and io (some and full), rendered next to `Environment.LoadAvg1`.
- [ ] cgroup v2 variant: `memory.pressure`, `io.pressure`, `cpu.pressure`, and `memory.current` over `memory.max` for container limits.
- [ ] Upgrade `Classify`: `IO` when the on-CPU share is low and write or read syscalls per op and the sys share say so; `MemoryCapacity` on major faults, swaps or a memory `full` delta above zero.
- [ ] Document the fsync hole in the package doc.
- [ ] Parse tests on fixture files; the files are plain text.

## To verify

- The verification issue's fsync program result is quoted in the package doc.
- Expected, unmeasured: a pebble or sqlite run reports write bytes per op in the order of the database growth; the memory backend reports zero.

Part of #**EPIC**.

💘 Generated with Crush
