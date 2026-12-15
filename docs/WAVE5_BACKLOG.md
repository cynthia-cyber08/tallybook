<!-- GENERATED FILE - DO NOT EDIT BY HAND.
     Source of truth: docs/WAVE5_BACKLOG.json
     Regenerate with: python3 scripts/gen-wave-backlog.py  (or `make backlog`)
     Any hand edit here is lost on the next regeneration. -->

# Wave 5 backlog

**96 issues · 9850 points.**

| Tier | Label | Count | Points each | Subtotal |
|---|---|---:|---:|---:|
| high | `complexity: high` | 0 | 200 | 0 |
| medium | `complexity: medium` | 5 | 150 | 750 |
| low | `complexity: low` | 91 | 100 | 9100 |
| **total** | | **96** | | **9850** |

Complexity uses this repository's existing `complexity: low|medium|high` labels (see `gh label list`); `trivial` in the wave brief maps to `low`. Grades describe real scope, per `MAINTAINER.md` section 2 — they are not adjusted to reach a point total.

`area` is taken from the commit scopes `CONTRIBUTING.md` already defines, since the repository has no `area:` labels. It appears in each issue body rather than as a label.

---

## 1. test(anchor): cover the anchor ticker loop

`complexity: medium` · 150 points · area `anchor`

**What's wrong.** `go tool cover -func` reports **0.0%** for Run at internal/anchor/anchor.go:215. This is the loop that actually drives the component in production — every other function in the package is reached only because Run calls it. CLAUDE.md §8 requires every I/O function to take a context and honour cancellation; nothing currently proves this one does, so a daemon that ignores shutdown, or that dies on the first transient error instead of continuing, would ship unnoticed.

**Proposed fix.** anchor.Run at internal/anchor/anchor.go:215 measures 0% coverage. Cover the loop itself: that it ticks on the configured interval, that it honours context cancellation, and that an error from one iteration does not stop the loop.

**Acceptance criteria**

1. Run at internal/anchor/anchor.go:215 reports non-zero coverage
2. A test asserts Run returns when its context is cancelled, rather than blocking
3. A test asserts an error from one iteration is logged and the loop continues to the next tick
4. The test injects a short interval rather than waiting on the production one, and does not sleep for real time it does not need

**Guidance**

- Drive the loop with a short interval and a cancellable context; assert on the number of iterations observed, not on wall-clock timing.
- CLAUDE.md §8 forbids `fmt.Println` and bare `log` — if you assert on log output, capture the `slog` handler rather than stdout.
- Do not change Run's behaviour to make it testable without saying so in the PR; this is a test-only change.

**Entry point:** `internal/anchor/anchor.go`

---

## 2. test(indexer): cover the indexer ticker loop

`complexity: medium` · 150 points · area `indexer`

**What's wrong.** `go tool cover -func` reports **0.0%** for Run at internal/indexer/ingest.go:423. This is the loop that actually drives the component in production — every other function in the package is reached only because Run calls it. CLAUDE.md §8 requires every I/O function to take a context and honour cancellation; nothing currently proves this one does, so a daemon that ignores shutdown, or that dies on the first transient error instead of continuing, would ship unnoticed.

**Proposed fix.** indexer.Run at internal/indexer/ingest.go:423 measures 0% coverage. Cover the loop itself: that it ticks on the configured interval, that it honours context cancellation, and that an error from one iteration does not stop the loop.

**Acceptance criteria**

1. Run at internal/indexer/ingest.go:423 reports non-zero coverage
2. A test asserts Run returns when its context is cancelled, rather than blocking
3. A test asserts an error from one iteration is logged and the loop continues to the next tick
4. The test injects a short interval rather than waiting on the production one, and does not sleep for real time it does not need

**Guidance**

- Drive the loop with a short interval and a cancellable context; assert on the number of iterations observed, not on wall-clock timing.
- CLAUDE.md §8 forbids `fmt.Println` and bare `log` — if you assert on log output, capture the `slog` handler rather than stdout.
- Do not change Run's behaviour to make it testable without saying so in the PR; this is a test-only change.

**Entry point:** `internal/indexer/ingest.go`

---

## 3. test(meter): cover the meter ticker loop

`complexity: medium` · 150 points · area `meter`

**What's wrong.** `go tool cover -func` reports **0.0%** for Run at internal/meter/period.go:355. This is the loop that actually drives the component in production — every other function in the package is reached only because Run calls it. CLAUDE.md §8 requires every I/O function to take a context and honour cancellation; nothing currently proves this one does, so a daemon that ignores shutdown, or that dies on the first transient error instead of continuing, would ship unnoticed.

**Proposed fix.** meter.Run at internal/meter/period.go:355 measures 0% coverage. Cover the loop itself: that it ticks on the configured interval, that it honours context cancellation, and that an error from one iteration does not stop the loop.

**Acceptance criteria**

1. Run at internal/meter/period.go:355 reports non-zero coverage
2. A test asserts Run returns when its context is cancelled, rather than blocking
3. A test asserts an error from one iteration is logged and the loop continues to the next tick
4. The test injects a short interval rather than waiting on the production one, and does not sleep for real time it does not need

**Guidance**

- Drive the loop with a short interval and a cancellable context; assert on the number of iterations observed, not on wall-clock timing.
- CLAUDE.md §8 forbids `fmt.Println` and bare `log` — if you assert on log output, capture the `slog` handler rather than stdout.
- Do not change Run's behaviour to make it testable without saying so in the PR; this is a test-only change.

**Entry point:** `internal/meter/period.go`

---

## 4. test(pricebook): cover the pricebook ticker loop

`complexity: medium` · 150 points · area `pricebook`

**What's wrong.** `go tool cover -func` reports **0.0%** for Run at internal/pricebook/pricebook.go:239. This is the loop that actually drives the component in production — every other function in the package is reached only because Run calls it. CLAUDE.md §8 requires every I/O function to take a context and honour cancellation; nothing currently proves this one does, so a daemon that ignores shutdown, or that dies on the first transient error instead of continuing, would ship unnoticed.

**Proposed fix.** pricebook.Run at internal/pricebook/pricebook.go:239 measures 0% coverage. Cover the loop itself: that it ticks on the configured interval, that it honours context cancellation, and that an error from one iteration does not stop the loop.

**Acceptance criteria**

1. Run at internal/pricebook/pricebook.go:239 reports non-zero coverage
2. A test asserts Run returns when its context is cancelled, rather than blocking
3. A test asserts an error from one iteration is logged and the loop continues to the next tick
4. The test injects a short interval rather than waiting on the production one, and does not sleep for real time it does not need

**Guidance**

- Drive the loop with a short interval and a cancellable context; assert on the number of iterations observed, not on wall-clock timing.
- CLAUDE.md §8 forbids `fmt.Println` and bare `log` — if you assert on log output, capture the `slog` handler rather than stdout.
- Do not change Run's behaviour to make it testable without saying so in the PR; this is a test-only change.

**Entry point:** `internal/pricebook/pricebook.go`

---

## 5. test(settle): cover the settle ticker loop

`complexity: medium` · 150 points · area `settle`

**What's wrong.** `go tool cover -func` reports **0.0%** for Run at internal/settle/daemon.go:184. This is the loop that actually drives the component in production — every other function in the package is reached only because Run calls it. CLAUDE.md §8 requires every I/O function to take a context and honour cancellation; nothing currently proves this one does, so a daemon that ignores shutdown, or that dies on the first transient error instead of continuing, would ship unnoticed.

**Proposed fix.** settle.Run at internal/settle/daemon.go:184 measures 0% coverage. Cover the loop itself: that it ticks on the configured interval, that it honours context cancellation, and that an error from one iteration does not stop the loop.

**Acceptance criteria**

1. Run at internal/settle/daemon.go:184 reports non-zero coverage
2. A test asserts Run returns when its context is cancelled, rather than blocking
3. A test asserts an error from one iteration is logged and the loop continues to the next tick
4. The test injects a short interval rather than waiting on the production one, and does not sleep for real time it does not need

**Guidance**

- Drive the loop with a short interval and a cancellable context; assert on the number of iterations observed, not on wall-clock timing.
- CLAUDE.md §8 forbids `fmt.Println` and bare `log` — if you assert on log output, capture the `slog` handler rather than stdout.
- Do not change Run's behaviour to make it testable without saying so in the PR; this is a test-only change.

**Entry point:** `internal/settle/daemon.go`

---

## 6. test(collector): cover the untested branches of CurrentLedger

`complexity: low` · 100 points · area `workspace`

**What's wrong.** `go tool cover -func` reports **0.0%** for this exported function at cmd/collector/main.go:241. Nothing in the suite executes it, so neither its success path nor any error it returns is pinned. CLAUDE.md §8 is explicit that every error path is tested, not just happy paths.

**Proposed fix.** CurrentLedger at cmd/collector/main.go:241 measures 0% coverage — no test reaches it at all. Add tests covering its success path and each error path it can return.

**Acceptance criteria**

1. CurrentLedger at cmd/collector/main.go:241 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./cmd/collector/ -coverprofile=cover.out && go tool cover -func=cover.out | grep CurrentLedger` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `cmd/collector/main.go`

---

## 7. test(settler): cover the untested branches of CurrentLedger

`complexity: low` · 100 points · area `workspace`

**What's wrong.** `go tool cover -func` reports **0.0%** for this exported function at cmd/settler/main.go:163. Nothing in the suite executes it, so neither its success path nor any error it returns is pinned. CLAUDE.md §8 is explicit that every error path is tested, not just happy paths.

**Proposed fix.** CurrentLedger at cmd/settler/main.go:163 measures 0% coverage — no test reaches it at all. Add tests covering its success path and each error path it can return.

**Acceptance criteria**

1. CurrentLedger at cmd/settler/main.go:163 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./cmd/settler/ -coverprofile=cover.out && go tool cover -func=cover.out | grep CurrentLedger` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `cmd/settler/main.go`

---

## 8. test(meter): cover the untested branches of BilledAmount

`complexity: low` · 100 points · area `meter`

**What's wrong.** `go tool cover -func` reports **0.0%** for this exported function at internal/meter/anchor.go:336. Nothing in the suite executes it, so neither its success path nor any error it returns is pinned. CLAUDE.md §8 is explicit that every error path is tested, not just happy paths.

**Proposed fix.** BilledAmount at internal/meter/anchor.go:336 measures 0% coverage — no test reaches it at all. Add tests covering its success path and each error path it can return.

**Acceptance criteria**

1. BilledAmount at internal/meter/anchor.go:336 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/meter/ -coverprofile=cover.out && go tool cover -func=cover.out | grep BilledAmount` to see the number move.
- This package's tests need Postgres (`docker compose up -d postgres`). `scripts/test-ci.sh` fails CI on a skipped test, so a test that silently skips is not a fix.

**Entry point:** `internal/meter/anchor.go`

---

## 9. test(meter): cover the untested branches of DueForAnchoring

`complexity: low` · 100 points · area `meter`

**What's wrong.** `go tool cover -func` reports **0.0%** for this exported function at internal/meter/anchor.go:390. Nothing in the suite executes it, so neither its success path nor any error it returns is pinned. CLAUDE.md §8 is explicit that every error path is tested, not just happy paths.

**Proposed fix.** DueForAnchoring at internal/meter/anchor.go:390 measures 0% coverage — no test reaches it at all. Add tests covering its success path and each error path it can return.

**Acceptance criteria**

1. DueForAnchoring at internal/meter/anchor.go:390 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/meter/ -coverprofile=cover.out && go tool cover -func=cover.out | grep DueForAnchoring` to see the number move.
- This package's tests need Postgres (`docker compose up -d postgres`). `scripts/test-ci.sh` fails CI on a skipped test, so a test that silently skips is not a fix.

**Entry point:** `internal/meter/anchor.go`

---

## 10. test(meter): cover the untested branches of UnresolvedAttempts

`complexity: low` · 100 points · area `meter`

**What's wrong.** `go tool cover -func` reports **0.0%** for this exported function at internal/meter/anchor.go:429. Nothing in the suite executes it, so neither its success path nor any error it returns is pinned. CLAUDE.md §8 is explicit that every error path is tested, not just happy paths.

**Proposed fix.** UnresolvedAttempts at internal/meter/anchor.go:429 measures 0% coverage — no test reaches it at all. Add tests covering its success path and each error path it can return.

**Acceptance criteria**

1. UnresolvedAttempts at internal/meter/anchor.go:429 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/meter/ -coverprofile=cover.out && go tool cover -func=cover.out | grep UnresolvedAttempts` to see the number move.
- This package's tests need Postgres (`docker compose up -d postgres`). `scripts/test-ci.sh` fails CI on a skipped test, so a test that silently skips is not a fix.

**Entry point:** `internal/meter/anchor.go`

---

## 11. test(pricebook): cover the untested branches of TTL

`complexity: low` · 100 points · area `pricebook`

**What's wrong.** `go tool cover -func` reports **0.0%** for this exported function at internal/pricebook/pricebook.go:182. Nothing in the suite executes it, so neither its success path nor any error it returns is pinned. CLAUDE.md §8 is explicit that every error path is tested, not just happy paths.

**Proposed fix.** TTL at internal/pricebook/pricebook.go:182 measures 0% coverage — no test reaches it at all. Add tests covering its success path and each error path it can return.

**Acceptance criteria**

1. TTL at internal/pricebook/pricebook.go:182 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/pricebook/ -coverprofile=cover.out && go tool cover -func=cover.out | grep TTL` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/pricebook/pricebook.go`

---

## 12. test(pricebook): cover the untested branches of operators

`complexity: low` · 100 points · area `pricebook`

**What's wrong.** `go tool cover -func` reports **0.0%** for this unexported function at internal/pricebook/pricebook.go:258. Nothing in the suite executes it, so neither its success path nor any error it returns is pinned. CLAUDE.md §8 is explicit that every error path is tested, not just happy paths.

**Proposed fix.** operators at internal/pricebook/pricebook.go:258 measures 0% coverage — no test reaches it at all. Add tests covering its success path and each error path it can return.

**Acceptance criteria**

1. operators at internal/pricebook/pricebook.go:258 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/pricebook/ -coverprofile=cover.out && go tool cover -func=cover.out | grep operators` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/pricebook/pricebook.go`

---

## 13. test(settle): cover the untested branches of defaultJitter

`complexity: low` · 100 points · area `settle`

**What's wrong.** `go tool cover -func` reports **0.0%** for this unexported function at internal/settle/retry.go:80. Nothing in the suite executes it, so neither its success path nor any error it returns is pinned. CLAUDE.md §8 is explicit that every error path is tested, not just happy paths.

**Proposed fix.** defaultJitter at internal/settle/retry.go:80 measures 0% coverage — no test reaches it at all. Add tests covering its success path and each error path it can return.

**Acceptance criteria**

1. defaultJitter at internal/settle/retry.go:80 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/settle/ -coverprofile=cover.out && go tool cover -func=cover.out | grep defaultJitter` to see the number move.
- This package's tests need Postgres (`docker compose up -d postgres`). `scripts/test-ci.sh` fails CI on a skipped test, so a test that silently skips is not a fix.

**Entry point:** `internal/settle/retry.go`

---

## 14. test(settle): cover the untested branches of realSleep

`complexity: low` · 100 points · area `settle`

**What's wrong.** `go tool cover -func` reports **0.0%** for this unexported function at internal/settle/retry.go:88. Nothing in the suite executes it, so neither its success path nor any error it returns is pinned. CLAUDE.md §8 is explicit that every error path is tested, not just happy paths.

**Proposed fix.** realSleep at internal/settle/retry.go:88 measures 0% coverage — no test reaches it at all. Add tests covering its success path and each error path it can return.

**Acceptance criteria**

1. realSleep at internal/settle/retry.go:88 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/settle/ -coverprofile=cover.out && go tool cover -func=cover.out | grep realSleep` to see the number move.
- This package's tests need Postgres (`docker compose up -d postgres`). `scripts/test-ci.sh` fails CI on a skipped test, so a test that silently skips is not a fix.

**Entry point:** `internal/settle/retry.go`

---

## 15. test(stellar): cover the untested branches of ExtendStatementTTL

`complexity: low` · 100 points · area `stellar` · `good first issue`

**What's wrong.** `go tool cover -func` reports **0.0%** for this exported function at internal/stellar/registry.go:264. Nothing in the suite executes it, so neither its success path nor any error it returns is pinned. CLAUDE.md §8 is explicit that every error path is tested, not just happy paths.

**Proposed fix.** ExtendStatementTTL at internal/stellar/registry.go:264 measures 0% coverage — no test reaches it at all. Add tests covering its success path and each error path it can return.

**Acceptance criteria**

1. ExtendStatementTTL at internal/stellar/registry.go:264 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/stellar/ -coverprofile=cover.out && go tool cover -func=cover.out | grep ExtendStatementTTL` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/stellar/registry.go`

---

## 16. test(meter): cover the untested branches of recordAttempt

`complexity: low` · 100 points · area `meter`

**What's wrong.** `go tool cover -func` reports **33.3%** for this unexported function at internal/meter/anchor.go:273. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** recordAttempt at internal/meter/anchor.go:273 measures 33.3% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. recordAttempt at internal/meter/anchor.go:273 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/meter/ -coverprofile=cover.out && go tool cover -func=cover.out | grep recordAttempt` to see the number move.
- This package's tests need Postgres (`docker compose up -d postgres`). `scripts/test-ci.sh` fails CI on a skipped test, so a test that silently skips is not a fix.

**Entry point:** `internal/meter/anchor.go`

---

## 17. test(meter): cover the untested branches of openPeriod

`complexity: low` · 100 points · area `meter`

**What's wrong.** `go tool cover -func` reports **33.3%** for this unexported function at internal/meter/period.go:83. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** openPeriod at internal/meter/period.go:83 measures 33.3% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. openPeriod at internal/meter/period.go:83 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/meter/ -coverprofile=cover.out && go tool cover -func=cover.out | grep openPeriod` to see the number move.
- This package's tests need Postgres (`docker compose up -d postgres`). `scripts/test-ci.sh` fails CI on a skipped test, so a test that silently skips is not a fix.

**Entry point:** `internal/meter/period.go`

---

## 18. test(stellar): cover the untested branches of decodeOptionalAddress

`complexity: low` · 100 points · area `stellar` · `good first issue`

**What's wrong.** `go tool cover -func` reports **33.3%** for this unexported function at internal/stellar/registry.go:386. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** decodeOptionalAddress at internal/stellar/registry.go:386 measures 33.3% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. decodeOptionalAddress at internal/stellar/registry.go:386 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/stellar/ -coverprofile=cover.out && go tool cover -func=cover.out | grep decodeOptionalAddress` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/stellar/registry.go`

---

## 19. test(config): cover the untested branches of parseLogLevel

`complexity: low` · 100 points · area `config` · `good first issue`

**What's wrong.** `go tool cover -func` reports **50%** for this unexported function at internal/config/config.go:559. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** parseLogLevel at internal/config/config.go:559 measures 50% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. parseLogLevel at internal/config/config.go:559 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/config/ -coverprofile=cover.out && go tool cover -func=cover.out | grep parseLogLevel` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/config/config.go`

---

## 20. test(stellar): cover the untested branches of pollTransaction

`complexity: low` · 100 points · area `stellar` · `good first issue`

**What's wrong.** `go tool cover -func` reports **54.5%** for this unexported function at internal/stellar/invoke.go:645. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** pollTransaction at internal/stellar/invoke.go:645 measures 54.5% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. pollTransaction at internal/stellar/invoke.go:645 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/stellar/ -coverprofile=cover.out && go tool cover -func=cover.out | grep pollTransaction` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/stellar/invoke.go`

---

## 21. test(stellar): cover the untested branches of decodeReturnValue

`complexity: low` · 100 points · area `stellar` · `good first issue`

**What's wrong.** `go tool cover -func` reports **60%** for this unexported function at internal/stellar/invoke.go:626. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** decodeReturnValue at internal/stellar/invoke.go:626 measures 60% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. decodeReturnValue at internal/stellar/invoke.go:626 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/stellar/ -coverprofile=cover.out && go tool cover -func=cover.out | grep decodeReturnValue` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/stellar/invoke.go`

---

## 22. test(stellar): cover the untested branches of decodeDispute

`complexity: low` · 100 points · area `stellar` · `good first issue`

**What's wrong.** `go tool cover -func` reports **60.4%** for this unexported function at internal/stellar/registry.go:561. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** decodeDispute at internal/stellar/registry.go:561 measures 60.4% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. decodeDispute at internal/stellar/registry.go:561 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/stellar/ -coverprofile=cover.out && go tool cover -func=cover.out | grep decodeDispute` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/stellar/registry.go`

---

## 23. test(stellar): cover the untested branches of authCredentialsAddressKey

`complexity: low` · 100 points · area `stellar` · `good first issue`

**What's wrong.** `go tool cover -func` reports **61.5%** for this unexported function at internal/stellar/invoke.go:326. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** authCredentialsAddressKey at internal/stellar/invoke.go:326 measures 61.5% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. authCredentialsAddressKey at internal/stellar/invoke.go:326 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/stellar/ -coverprofile=cover.out && go tool cover -func=cover.out | grep authCredentialsAddressKey` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/stellar/invoke.go`

---

## 24. test(store): cover the untested branches of Migrate

`complexity: low` · 100 points · area `store`

**What's wrong.** `go tool cover -func` reports **65.7%** for this exported function at internal/store/migrate.go:107. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** Migrate at internal/store/migrate.go:107 measures 65.7% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. Migrate at internal/store/migrate.go:107 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/store/ -coverprofile=cover.out && go tool cover -func=cover.out | grep Migrate` to see the number move.
- This package's tests need Postgres (`docker compose up -d postgres`). `scripts/test-ci.sh` fails CI on a skipped test, so a test that silently skips is not a fix.

**Entry point:** `internal/store/migrate.go`

---

## 25. test(config): cover the untested branches of String

`complexity: low` · 100 points · area `config` · `good first issue`

**What's wrong.** `go tool cover -func` reports **66.7%** for this exported function at internal/config/config.go:171. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** String at internal/config/config.go:171 measures 66.7% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. String at internal/config/config.go:171 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/config/ -coverprofile=cover.out && go tool cover -func=cover.out | grep String` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/config/config.go`

---

## 26. test(meter): cover the untested branches of derefOrEmpty

`complexity: low` · 100 points · area `meter`

**What's wrong.** `go tool cover -func` reports **66.7%** for this unexported function at internal/meter/period.go:281. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** derefOrEmpty at internal/meter/period.go:281 measures 66.7% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. derefOrEmpty at internal/meter/period.go:281 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/meter/ -coverprofile=cover.out && go tool cover -func=cover.out | grep derefOrEmpty` to see the number move.
- This package's tests need Postgres (`docker compose up -d postgres`). `scripts/test-ci.sh` fails CI on a skipped test, so a test that silently skips is not a fix.

**Entry point:** `internal/meter/period.go`

---

## 27. test(meter): cover the untested branches of CloseDuePeriods

`complexity: low` · 100 points · area `meter`

**What's wrong.** `go tool cover -func` reports **66.7%** for this exported function at internal/meter/period.go:306. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** CloseDuePeriods at internal/meter/period.go:306 measures 66.7% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. CloseDuePeriods at internal/meter/period.go:306 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/meter/ -coverprofile=cover.out && go tool cover -func=cover.out | grep CloseDuePeriods` to see the number move.
- This package's tests need Postgres (`docker compose up -d postgres`). `scripts/test-ci.sh` fails CI on a skipped test, so a test that silently skips is not a fix.

**Entry point:** `internal/meter/period.go`

---

## 28. test(stellar): cover the untested branches of decodeUnitEnumVariant

`complexity: low` · 100 points · area `stellar` · `good first issue`

**What's wrong.** `go tool cover -func` reports **66.7%** for this unexported function at internal/stellar/registry.go:349. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** decodeUnitEnumVariant at internal/stellar/registry.go:349 measures 66.7% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. decodeUnitEnumVariant at internal/stellar/registry.go:349 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/stellar/ -coverprofile=cover.out && go tool cover -func=cover.out | grep decodeUnitEnumVariant` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/stellar/registry.go`

---

## 29. test(stellar): cover the untested branches of scvOptionalAddress

`complexity: low` · 100 points · area `stellar` · `good first issue`

**What's wrong.** `go tool cover -func` reports **66.7%** for this unexported function at internal/stellar/registry.go:378. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** scvOptionalAddress at internal/stellar/registry.go:378 measures 66.7% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. scvOptionalAddress at internal/stellar/registry.go:378 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/stellar/ -coverprofile=cover.out && go tool cover -func=cover.out | grep scvOptionalAddress` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/stellar/registry.go`

---

## 30. test(stellar): cover the untested branches of decodeStatement

`complexity: low` · 100 points · area `stellar` · `good first issue`

**What's wrong.** `go tool cover -func` reports **67.8%** for this unexported function at internal/stellar/registry.go:410. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** decodeStatement at internal/stellar/registry.go:410 measures 67.8% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. decodeStatement at internal/stellar/registry.go:410 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/stellar/ -coverprofile=cover.out && go tool cover -func=cover.out | grep decodeStatement` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/stellar/registry.go`

---

## 31. test(anchor): cover the untested branches of ReconcileUnresolved

`complexity: low` · 100 points · area `anchor`

**What's wrong.** `go tool cover -func` reports **68.8%** for this exported function at internal/anchor/anchor.go:133. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** ReconcileUnresolved at internal/anchor/anchor.go:133 measures 68.8% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. ReconcileUnresolved at internal/anchor/anchor.go:133 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/anchor/ -coverprofile=cover.out && go tool cover -func=cover.out | grep ReconcileUnresolved` to see the number move.
- This package's tests need Postgres (`docker compose up -d postgres`). `scripts/test-ci.sh` fails CI on a skipped test, so a test that silently skips is not a fix.

**Entry point:** `internal/anchor/anchor.go`

---

## 32. test(settle): cover the untested branches of recordOrFindIntent

`complexity: low` · 100 points · area `settle`

**What's wrong.** `go tool cover -func` reports **69.2%** for this unexported function at internal/settle/submit.go:200. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** recordOrFindIntent at internal/settle/submit.go:200 measures 69.2% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. recordOrFindIntent at internal/settle/submit.go:200 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/settle/ -coverprofile=cover.out && go tool cover -func=cover.out | grep recordOrFindIntent` to see the number move.
- This package's tests need Postgres (`docker compose up -d postgres`). `scripts/test-ci.sh` fails CI on a skipped test, so a test that silently skips is not a fix.

**Entry point:** `internal/settle/submit.go`

---

## 33. test(stellar): cover the untested branches of Anchor

`complexity: low` · 100 points · area `stellar` · `good first issue`

**What's wrong.** `go tool cover -func` reports **69.2%** for this exported function at internal/stellar/registry.go:91. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** Anchor at internal/stellar/registry.go:91 measures 69.2% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. Anchor at internal/stellar/registry.go:91 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/stellar/ -coverprofile=cover.out && go tool cover -func=cover.out | grep Anchor` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/stellar/registry.go`

---

## 34. test(stellar): cover the untested branches of decodePriceBookVersion

`complexity: low` · 100 points · area `stellar` · `good first issue`

**What's wrong.** `go tool cover -func` reports **69.6%** for this unexported function at internal/stellar/pricebook.go:133. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** decodePriceBookVersion at internal/stellar/pricebook.go:133 measures 69.6% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. decodePriceBookVersion at internal/stellar/pricebook.go:133 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/stellar/ -coverprofile=cover.out && go tool cover -func=cover.out | grep decodePriceBookVersion` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/stellar/pricebook.go`

---

## 35. test(indexer): cover the untested branches of filters

`complexity: low` · 100 points · area `indexer`

**What's wrong.** `go tool cover -func` reports **70%** for this unexported function at internal/indexer/ingest.go:224. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** filters at internal/indexer/ingest.go:224 measures 70% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. filters at internal/indexer/ingest.go:224 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/indexer/ -coverprofile=cover.out && go tool cover -func=cover.out | grep filters` to see the number move.
- This package's tests need Postgres (`docker compose up -d postgres`). `scripts/test-ci.sh` fails CI on a skipped test, so a test that silently skips is not a fix.

**Entry point:** `internal/indexer/ingest.go`

---

## 36. test(stellar): cover the untested branches of PrepareCommitment

`complexity: low` · 100 points · area `stellar` · `good first issue`

**What's wrong.** `go tool cover -func` reports **70%** for this exported function at internal/stellar/channel.go:116. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** PrepareCommitment at internal/stellar/channel.go:116 measures 70% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. PrepareCommitment at internal/stellar/channel.go:116 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/stellar/ -coverprofile=cover.out && go tool cover -func=cover.out | grep PrepareCommitment` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/stellar/channel.go`

---

## 37. test(stellar): cover the untested branches of GetStatement

`complexity: low` · 100 points · area `stellar` · `good first issue`

**What's wrong.** `go tool cover -func` reports **70%** for this exported function at internal/stellar/registry.go:278. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** GetStatement at internal/stellar/registry.go:278 measures 70% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. GetStatement at internal/stellar/registry.go:278 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/stellar/ -coverprofile=cover.out && go tool cover -func=cover.out | grep GetStatement` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/stellar/registry.go`

---

## 38. test(stellar): cover the untested branches of GetDispute

`complexity: low` · 100 points · area `stellar` · `good first issue`

**What's wrong.** `go tool cover -func` reports **70%** for this exported function at internal/stellar/registry.go:324. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** GetDispute at internal/stellar/registry.go:324 measures 70% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. GetDispute at internal/stellar/registry.go:324 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/stellar/ -coverprofile=cover.out && go tool cover -func=cover.out | grep GetDispute` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/stellar/registry.go`

---

## 39. test(stellar): cover the untested branches of invokeAndSubmit

`complexity: low` · 100 points · area `stellar` · `good first issue`

**What's wrong.** `go tool cover -func` reports **70.5%** for this unexported function at internal/stellar/invoke.go:349. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** invokeAndSubmit at internal/stellar/invoke.go:349 measures 70.5% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. invokeAndSubmit at internal/stellar/invoke.go:349 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/stellar/ -coverprofile=cover.out && go tool cover -func=cover.out | grep invokeAndSubmit` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/stellar/invoke.go`

---

## 40. test(meter): cover the untested branches of ReconcileAnchoring

`complexity: low` · 100 points · area `meter`

**What's wrong.** `go tool cover -func` reports **71%** for this exported function at internal/meter/anchor.go:600. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** ReconcileAnchoring at internal/meter/anchor.go:600 measures 71% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. ReconcileAnchoring at internal/meter/anchor.go:600 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/meter/ -coverprofile=cover.out && go tool cover -func=cover.out | grep ReconcileAnchoring` to see the number move.
- This package's tests need Postgres (`docker compose up -d postgres`). `scripts/test-ci.sh` fails CI on a skipped test, so a test that silently skips is not a fix.

**Entry point:** `internal/meter/anchor.go`

---

## 41. test(stellar): cover the untested branches of RefundWaitingPeriod

`complexity: low` · 100 points · area `stellar` · `good first issue`

**What's wrong.** `go tool cover -func` reports **71.4%** for this exported function at internal/stellar/channel.go:79. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** RefundWaitingPeriod at internal/stellar/channel.go:79 measures 71.4% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. RefundWaitingPeriod at internal/stellar/channel.go:79 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/stellar/ -coverprofile=cover.out && go tool cover -func=cover.out | grep RefundWaitingPeriod` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/stellar/channel.go`

---

## 42. test(stellar): cover the untested branches of readAddress

`complexity: low` · 100 points · area `stellar` · `good first issue`

**What's wrong.** `go tool cover -func` reports **71.4%** for this unexported function at internal/stellar/channel.go:238. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** readAddress at internal/stellar/channel.go:238 measures 71.4% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. readAddress at internal/stellar/channel.go:238 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/stellar/ -coverprofile=cover.out && go tool cover -func=cover.out | grep readAddress` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/stellar/channel.go`

---

## 43. test(stellar): cover the untested branches of readI128

`complexity: low` · 100 points · area `stellar` · `good first issue`

**What's wrong.** `go tool cover -func` reports **71.4%** for this unexported function at internal/stellar/channel.go:250. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** readI128 at internal/stellar/channel.go:250 measures 71.4% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. readI128 at internal/stellar/channel.go:250 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/stellar/ -coverprofile=cover.out && go tool cover -func=cover.out | grep readI128` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/stellar/channel.go`

---

## 44. test(stellar): cover the untested branches of fetchSequenceNumber

`complexity: low` · 100 points · area `stellar` · `good first issue`

**What's wrong.** `go tool cover -func` reports **71.4%** for this unexported function at internal/stellar/invoke.go:572. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** fetchSequenceNumber at internal/stellar/invoke.go:572 measures 71.4% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. fetchSequenceNumber at internal/stellar/invoke.go:572 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/stellar/ -coverprofile=cover.out && go tool cover -func=cover.out | grep fetchSequenceNumber` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/stellar/invoke.go`

---

## 45. test(stellar): cover the untested branches of VerifyUsage

`complexity: low` · 100 points · area `stellar` · `good first issue`

**What's wrong.** `go tool cover -func` reports **71.4%** for this exported function at internal/stellar/registry.go:155. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** VerifyUsage at internal/stellar/registry.go:155 measures 71.4% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. VerifyUsage at internal/stellar/registry.go:155 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/stellar/ -coverprofile=cover.out && go tool cover -func=cover.out | grep VerifyUsage` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/stellar/registry.go`

---

## 46. test(stellar): cover the untested branches of ResolveDisputeArgs

`complexity: low` · 100 points · area `stellar` · `good first issue`

**What's wrong.** `go tool cover -func` reports **71.4%** for this exported function at internal/stellar/registry.go:202. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** ResolveDisputeArgs at internal/stellar/registry.go:202 measures 71.4% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. ResolveDisputeArgs at internal/stellar/registry.go:202 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/stellar/ -coverprofile=cover.out && go tool cover -func=cover.out | grep ResolveDisputeArgs` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/stellar/registry.go`

---

## 47. test(stellar): cover the untested branches of ResolveDispute

`complexity: low` · 100 points · area `stellar` · `good first issue`

**What's wrong.** `go tool cover -func` reports **71.4%** for this exported function at internal/stellar/registry.go:242. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** ResolveDispute at internal/stellar/registry.go:242 measures 71.4% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. ResolveDispute at internal/stellar/registry.go:242 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/stellar/ -coverprofile=cover.out && go tool cover -func=cover.out | grep ResolveDispute` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/stellar/registry.go`

---

## 48. test(indexer): cover the untested branches of run

`complexity: low` · 100 points · area `workspace`

**What's wrong.** `go tool cover -func` reports **71.9%** for this unexported function at cmd/indexer/main.go:54. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** run at cmd/indexer/main.go:54 measures 71.9% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. run at cmd/indexer/main.go:54 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./cmd/indexer/ -coverprofile=cover.out && go tool cover -func=cover.out | grep run` to see the number move.
- This package's tests need Postgres (`docker compose up -d postgres`). `scripts/test-ci.sh` fails CI on a skipped test, so a test that silently skips is not a fix.

**Entry point:** `cmd/indexer/main.go`

---

## 49. test(stellar): cover the untested branches of DecodeStatementAnchorEvent

`complexity: low` · 100 points · area `stellar` · `good first issue`

**What's wrong.** `go tool cover -func` reports **72%** for this exported function at internal/stellar/events.go:146. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** DecodeStatementAnchorEvent at internal/stellar/events.go:146 measures 72% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. DecodeStatementAnchorEvent at internal/stellar/events.go:146 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/stellar/ -coverprofile=cover.out && go tool cover -func=cover.out | grep DecodeStatementAnchorEvent` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/stellar/events.go`

---

## 50. test(stellar): cover the untested branches of ListStatements

`complexity: low` · 100 points · area `stellar` · `good first issue`

**What's wrong.** `go tool cover -func` reports **72.2%** for this exported function at internal/stellar/registry.go:296. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** ListStatements at internal/stellar/registry.go:296 measures 72.2% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. ListStatements at internal/stellar/registry.go:296 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/stellar/ -coverprofile=cover.out && go tool cover -func=cover.out | grep ListStatements` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/stellar/registry.go`

---

## 51. test(stellar): cover the untested branches of DecodeChannelOpenEvent

`complexity: low` · 100 points · area `stellar` · `good first issue`

**What's wrong.** `go tool cover -func` reports **72.7%** for this exported function at internal/stellar/events.go:291. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** DecodeChannelOpenEvent at internal/stellar/events.go:291 measures 72.7% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. DecodeChannelOpenEvent at internal/stellar/events.go:291 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/stellar/ -coverprofile=cover.out && go tool cover -func=cover.out | grep DecodeChannelOpenEvent` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/stellar/events.go`

---

## 52. test(stellar): cover the untested branches of VersionAt

`complexity: low` · 100 points · area `stellar` · `good first issue`

**What's wrong.** `go tool cover -func` reports **72.7%** for this exported function at internal/stellar/pricebook.go:71. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** VersionAt at internal/stellar/pricebook.go:71 measures 72.7% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. VersionAt at internal/stellar/pricebook.go:71 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/stellar/ -coverprofile=cover.out && go tool cover -func=cover.out | grep VersionAt` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/stellar/pricebook.go`

---

## 53. test(stellar): cover the untested branches of GetVersion

`complexity: low` · 100 points · area `stellar` · `good first issue`

**What's wrong.** `go tool cover -func` reports **72.7%** for this exported function at internal/stellar/pricebook.go:89. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** GetVersion at internal/stellar/pricebook.go:89 measures 72.7% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. GetVersion at internal/stellar/pricebook.go:89 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/stellar/ -coverprofile=cover.out && go tool cover -func=cover.out | grep GetVersion` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/stellar/pricebook.go`

---

## 54. test(stellar): cover the untested branches of Publish

`complexity: low` · 100 points · area `stellar` · `good first issue`

**What's wrong.** `go tool cover -func` reports **72.7%** for this exported function at internal/stellar/pricebook.go:111. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** Publish at internal/stellar/pricebook.go:111 measures 72.7% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. Publish at internal/stellar/pricebook.go:111 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/stellar/ -coverprofile=cover.out && go tool cover -func=cover.out | grep Publish` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/stellar/pricebook.go`

---

## 55. test(stellar): cover the untested branches of DecodeStatementResolveEvent

`complexity: low` · 100 points · area `stellar` · `good first issue`

**What's wrong.** `go tool cover -func` reports **73.7%** for this exported function at internal/stellar/events.go:243. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** DecodeStatementResolveEvent at internal/stellar/events.go:243 measures 73.7% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. DecodeStatementResolveEvent at internal/stellar/events.go:243 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/stellar/ -coverprofile=cover.out && go tool cover -func=cover.out | grep DecodeStatementResolveEvent` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/stellar/events.go`

---

## 56. test(settle): cover the untested branches of ReconcileSubmitting

`complexity: low` · 100 points · area `settle`

**What's wrong.** `go tool cover -func` reports **74.3%** for this exported function at internal/settle/submit.go:264. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** ReconcileSubmitting at internal/settle/submit.go:264 measures 74.3% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. ReconcileSubmitting at internal/settle/submit.go:264 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/settle/ -coverprofile=cover.out && go tool cover -func=cover.out | grep ReconcileSubmitting` to see the number move.
- This package's tests need Postgres (`docker compose up -d postgres`). `scripts/test-ci.sh` fails CI on a skipped test, so a test that silently skips is not a fix.

**Entry point:** `internal/settle/submit.go`

---

## 57. test(meter): cover the untested branches of markAttemptConfirmed

`complexity: low` · 100 points · area `meter`

**What's wrong.** `go tool cover -func` reports **75%** for this unexported function at internal/meter/anchor.go:297. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** markAttemptConfirmed at internal/meter/anchor.go:297 measures 75% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. markAttemptConfirmed at internal/meter/anchor.go:297 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/meter/ -coverprofile=cover.out && go tool cover -func=cover.out | grep markAttemptConfirmed` to see the number move.
- This package's tests need Postgres (`docker compose up -d postgres`). `scripts/test-ci.sh` fails CI on a skipped test, so a test that silently skips is not a fix.

**Entry point:** `internal/meter/anchor.go`

---

## 58. test(meter): cover the untested branches of markAttemptFailed

`complexity: low` · 100 points · area `meter`

**What's wrong.** `go tool cover -func` reports **75%** for this unexported function at internal/meter/anchor.go:308. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** markAttemptFailed at internal/meter/anchor.go:308 measures 75% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. markAttemptFailed at internal/meter/anchor.go:308 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/meter/ -coverprofile=cover.out && go tool cover -func=cover.out | grep markAttemptFailed` to see the number move.
- This package's tests need Postgres (`docker compose up -d postgres`). `scripts/test-ci.sh` fails CI on a skipped test, so a test that silently skips is not a fix.

**Entry point:** `internal/meter/anchor.go`

---

## 59. test(meter): cover the untested branches of markPeriodAnchored

`complexity: low` · 100 points · area `meter`

**What's wrong.** `go tool cover -func` reports **75%** for this unexported function at internal/meter/anchor.go:319. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** markPeriodAnchored at internal/meter/anchor.go:319 measures 75% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. markPeriodAnchored at internal/meter/anchor.go:319 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/meter/ -coverprofile=cover.out && go tool cover -func=cover.out | grep markPeriodAnchored` to see the number move.
- This package's tests need Postgres (`docker compose up -d postgres`). `scripts/test-ci.sh` fails CI on a skipped test, so a test that silently skips is not a fix.

**Entry point:** `internal/meter/anchor.go`

---

## 60. test(meter): cover the untested branches of EnsureOpenPeriod

`complexity: low` · 100 points · area `meter`

**What's wrong.** `go tool cover -func` reports **75%** for this exported function at internal/meter/period.go:146. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** EnsureOpenPeriod at internal/meter/period.go:146 measures 75% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. EnsureOpenPeriod at internal/meter/period.go:146 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/meter/ -coverprofile=cover.out && go tool cover -func=cover.out | grep EnsureOpenPeriod` to see the number move.
- This package's tests need Postgres (`docker compose up -d postgres`). `scripts/test-ci.sh` fails CI on a skipped test, so a test that silently skips is not a fix.

**Entry point:** `internal/meter/period.go`

---

## 61. test(pricebook): cover the untested branches of stale

`complexity: low` · 100 points · area `pricebook`

**What's wrong.** `go tool cover -func` reports **75%** for this unexported function at internal/pricebook/pricebook.go:269. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** stale at internal/pricebook/pricebook.go:269 measures 75% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. stale at internal/pricebook/pricebook.go:269 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/pricebook/ -coverprofile=cover.out && go tool cover -func=cover.out | grep stale` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/pricebook/pricebook.go`

---

## 62. test(pricebook): cover the untested branches of refreshInBackground

`complexity: low` · 100 points · area `pricebook`

**What's wrong.** `go tool cover -func` reports **75%** for this unexported function at internal/pricebook/pricebook.go:281. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** refreshInBackground at internal/pricebook/pricebook.go:281 measures 75% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. refreshInBackground at internal/pricebook/pricebook.go:281 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/pricebook/ -coverprofile=cover.out && go tool cover -func=cover.out | grep refreshInBackground` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/pricebook/pricebook.go`

---

## 63. test(settle): cover the untested branches of lastChainReadSeconds

`complexity: low` · 100 points · area `settle`

**What's wrong.** `go tool cover -func` reports **75%** for this unexported function at internal/settle/metrics.go:197. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** lastChainReadSeconds at internal/settle/metrics.go:197 measures 75% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. lastChainReadSeconds at internal/settle/metrics.go:197 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/settle/ -coverprofile=cover.out && go tool cover -func=cover.out | grep lastChainReadSeconds` to see the number move.
- This package's tests need Postgres (`docker compose up -d postgres`). `scripts/test-ci.sh` fails CI on a skipped test, so a test that silently skips is not a fix.

**Entry point:** `internal/settle/metrics.go`

---

## 64. test(stellar): cover the untested branches of randomNonce

`complexity: low` · 100 points · area `stellar` · `good first issue`

**What's wrong.** `go tool cover -func` reports **75%** for this unexported function at internal/stellar/invoke.go:282. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** randomNonce at internal/stellar/invoke.go:282 measures 75% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. randomNonce at internal/stellar/invoke.go:282 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/stellar/ -coverprofile=cover.out && go tool cover -func=cover.out | grep randomNonce` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/stellar/invoke.go`

---

## 65. test(stellar): cover the untested branches of accountIDFromAddress

`complexity: low` · 100 points · area `stellar` · `good first issue`

**What's wrong.** `go tool cover -func` reports **75%** for this unexported function at internal/stellar/invoke.go:547. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** accountIDFromAddress at internal/stellar/invoke.go:547 measures 75% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. accountIDFromAddress at internal/stellar/invoke.go:547 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/stellar/ -coverprofile=cover.out && go tool cover -func=cover.out | grep accountIDFromAddress` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/stellar/invoke.go`

---

## 66. test(stellar): cover the untested branches of decodeProtocol

`complexity: low` · 100 points · area `stellar` · `good first issue`

**What's wrong.** `go tool cover -func` reports **75%** for this unexported function at internal/stellar/registry.go:360. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** decodeProtocol at internal/stellar/registry.go:360 measures 75% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. decodeProtocol at internal/stellar/registry.go:360 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/stellar/ -coverprofile=cover.out && go tool cover -func=cover.out | grep decodeProtocol` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/stellar/registry.go`

---

## 67. test(stellar): cover the untested branches of decodeStatus

`complexity: low` · 100 points · area `stellar` · `good first issue`

**What's wrong.** `go tool cover -func` reports **75%** for this unexported function at internal/stellar/registry.go:368. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** decodeStatus at internal/stellar/registry.go:368 measures 75% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. decodeStatus at internal/stellar/registry.go:368 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/stellar/ -coverprofile=cover.out && go tool cover -func=cover.out | grep decodeStatus` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/stellar/registry.go`

---

## 68. test(stellar): cover the untested branches of decodeBytes32

`complexity: low` · 100 points · area `stellar` · `good first issue`

**What's wrong.** `go tool cover -func` reports **75%** for this unexported function at internal/stellar/registry.go:397. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** decodeBytes32 at internal/stellar/registry.go:397 measures 75% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. decodeBytes32 at internal/stellar/registry.go:397 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/stellar/ -coverprofile=cover.out && go tool cover -func=cover.out | grep decodeBytes32` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/stellar/registry.go`

---

## 69. test(stellar): cover the untested branches of GetEvents

`complexity: low` · 100 points · area `stellar` · `good first issue`

**What's wrong.** `go tool cover -func` reports **75%** for this exported function at internal/stellar/rpc.go:191. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** GetEvents at internal/stellar/rpc.go:191 measures 75% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. GetEvents at internal/stellar/rpc.go:191 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/stellar/ -coverprofile=cover.out && go tool cover -func=cover.out | grep GetEvents` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/stellar/rpc.go`

---

## 70. test(stellar): cover the untested branches of SimulateTransaction

`complexity: low` · 100 points · area `stellar` · `good first issue`

**What's wrong.** `go tool cover -func` reports **75%** for this exported function at internal/stellar/rpc.go:290. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** SimulateTransaction at internal/stellar/rpc.go:290 measures 75% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. SimulateTransaction at internal/stellar/rpc.go:290 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/stellar/ -coverprofile=cover.out && go tool cover -func=cover.out | grep SimulateTransaction` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/stellar/rpc.go`

---

## 71. test(stellar): cover the untested branches of DecodeAddress

`complexity: low` · 100 points · area `stellar` · `good first issue`

**What's wrong.** `go tool cover -func` reports **75%** for this exported function at internal/stellar/xdr.go:261. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** DecodeAddress at internal/stellar/xdr.go:261 measures 75% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. DecodeAddress at internal/stellar/xdr.go:261 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/stellar/ -coverprofile=cover.out && go tool cover -func=cover.out | grep DecodeAddress` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/stellar/xdr.go`

---

## 72. test(stellar): cover the untested branches of MapField

`complexity: low` · 100 points · area `stellar` · `good first issue`

**What's wrong.** `go tool cover -func` reports **75%** for this exported function at internal/stellar/xdr.go:314. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** MapField at internal/stellar/xdr.go:314 measures 75% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. MapField at internal/stellar/xdr.go:314 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/stellar/ -coverprofile=cover.out && go tool cover -func=cover.out | grep MapField` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/stellar/xdr.go`

---

## 73. test(stellar): cover the untested branches of MarshalScValBase64

`complexity: low` · 100 points · area `stellar` · `good first issue`

**What's wrong.** `go tool cover -func` reports **75%** for this exported function at internal/stellar/xdr.go:326. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** MarshalScValBase64 at internal/stellar/xdr.go:326 measures 75% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. MarshalScValBase64 at internal/stellar/xdr.go:326 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/stellar/ -coverprofile=cover.out && go tool cover -func=cover.out | grep MarshalScValBase64` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/stellar/xdr.go`

---

## 74. test(store): cover the untested branches of Migrations

`complexity: low` · 100 points · area `store`

**What's wrong.** `go tool cover -func` reports **75%** for this exported function at internal/store/migrations_fs.go:18. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** Migrations at internal/store/migrations_fs.go:18 measures 75% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. Migrations at internal/store/migrations_fs.go:18 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/store/ -coverprofile=cover.out && go tool cover -func=cover.out | grep Migrations` to see the number move.
- This package's tests need Postgres (`docker compose up -d postgres`). `scripts/test-ci.sh` fails CI on a skipped test, so a test that silently skips is not a fix.

**Entry point:** `internal/store/migrations_fs.go`

---

## 75. test(pricebook): cover the untested branches of Fetch

`complexity: low` · 100 points · area `pricebook`

**What's wrong.** `go tool cover -func` reports **76.9%** for this exported function at internal/pricebook/fetch.go:44. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** Fetch at internal/pricebook/fetch.go:44 measures 76.9% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. Fetch at internal/pricebook/fetch.go:44 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/pricebook/ -coverprofile=cover.out && go tool cover -func=cover.out | grep Fetch` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/pricebook/fetch.go`

---

## 76. test(settle): cover the untested branches of resolved

`complexity: low` · 100 points · area `settle`

**What's wrong.** `go tool cover -func` reports **76.9%** for this unexported function at internal/settle/retry.go:99. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** resolved at internal/settle/retry.go:99 measures 76.9% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. resolved at internal/settle/retry.go:99 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/settle/ -coverprofile=cover.out && go tool cover -func=cover.out | grep resolved` to see the number move.
- This package's tests need Postgres (`docker compose up -d postgres`). `scripts/test-ci.sh` fails CI on a skipped test, so a test that silently skips is not a fix.

**Entry point:** `internal/settle/retry.go`

---

## 77. test(store): cover the untested branches of appliedVersions

`complexity: low` · 100 points · area `store`

**What's wrong.** `go tool cover -func` reports **76.9%** for this unexported function at internal/store/migrate.go:170. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** appliedVersions at internal/store/migrate.go:170 measures 76.9% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. appliedVersions at internal/store/migrate.go:170 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/store/ -coverprofile=cover.out && go tool cover -func=cover.out | grep appliedVersions` to see the number move.
- This package's tests need Postgres (`docker compose up -d postgres`). `scripts/test-ci.sh` fails CI on a skipped test, so a test that silently skips is not a fix.

**Entry point:** `internal/store/migrate.go`

---

## 78. test(settler): cover the untested branches of run

`complexity: low` · 100 points · area `workspace`

**What's wrong.** `go tool cover -func` reports **77%** for this unexported function at cmd/settler/main.go:55. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** run at cmd/settler/main.go:55 measures 77% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. run at cmd/settler/main.go:55 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./cmd/settler/ -coverprofile=cover.out && go tool cover -func=cover.out | grep run` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `cmd/settler/main.go`

---

## 79. test(indexer): cover the untested branches of applyChannelClose

`complexity: low` · 100 points · area `indexer`

**What's wrong.** `go tool cover -func` reports **77.8%** for this unexported function at internal/indexer/channels.go:106. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** applyChannelClose at internal/indexer/channels.go:106 measures 77.8% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. applyChannelClose at internal/indexer/channels.go:106 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/indexer/ -coverprofile=cover.out && go tool cover -func=cover.out | grep applyChannelClose` to see the number move.
- This package's tests need Postgres (`docker compose up -d postgres`). `scripts/test-ci.sh` fails CI on a skipped test, so a test that silently skips is not a fix.

**Entry point:** `internal/indexer/channels.go`

---

## 80. test(indexer): cover the untested branches of ServeHTTP

`complexity: low` · 100 points · area `indexer`

**What's wrong.** `go tool cover -func` reports **77.8%** for this exported function at internal/indexer/metrics.go:22. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** ServeHTTP at internal/indexer/metrics.go:22 measures 77.8% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. ServeHTTP at internal/indexer/metrics.go:22 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/indexer/ -coverprofile=cover.out && go tool cover -func=cover.out | grep ServeHTTP` to see the number move.
- This package's tests need Postgres (`docker compose up -d postgres`). `scripts/test-ci.sh` fails CI on a skipped test, so a test that silently skips is not a fix.

**Entry point:** `internal/indexer/metrics.go`

---

## 81. test(meter): cover the untested branches of AnchorPeriod

`complexity: low` · 100 points · area `meter`

**What's wrong.** `go tool cover -func` reports **77.8%** for this exported function at internal/meter/anchor.go:479. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** AnchorPeriod at internal/meter/anchor.go:479 measures 77.8% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. AnchorPeriod at internal/meter/anchor.go:479 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/meter/ -coverprofile=cover.out && go tool cover -func=cover.out | grep AnchorPeriod` to see the number move.
- This package's tests need Postgres (`docker compose up -d postgres`). `scripts/test-ci.sh` fails CI on a skipped test, so a test that silently skips is not a fix.

**Entry point:** `internal/meter/anchor.go`

---

## 82. test(meter): cover the untested branches of closeBoundaryFor

`complexity: low` · 100 points · area `meter`

**What's wrong.** `go tool cover -func` reports **77.8%** for this unexported function at internal/meter/period.go:195. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** closeBoundaryFor at internal/meter/period.go:195 measures 77.8% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. closeBoundaryFor at internal/meter/period.go:195 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/meter/ -coverprofile=cover.out && go tool cover -func=cover.out | grep closeBoundaryFor` to see the number move.
- This package's tests need Postgres (`docker compose up -d postgres`). `scripts/test-ci.sh` fails CI on a skipped test, so a test that silently skips is not a fix.

**Entry point:** `internal/meter/period.go`

---

## 83. test(stellar): cover the untested branches of SimulateCall

`complexity: low` · 100 points · area `stellar` · `good first issue`

**What's wrong.** `go tool cover -func` reports **77.8%** for this exported function at internal/stellar/invoke.go:57. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** SimulateCall at internal/stellar/invoke.go:57 measures 77.8% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. SimulateCall at internal/stellar/invoke.go:57 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/stellar/ -coverprofile=cover.out && go tool cover -func=cover.out | grep SimulateCall` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/stellar/invoke.go`

---

## 84. test(meter): cover the untested branches of fetchRequests

`complexity: low` · 100 points · area `meter`

**What's wrong.** `go tool cover -func` reports **79.2%** for this unexported function at internal/meter/anchor.go:160. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** fetchRequests at internal/meter/anchor.go:160 measures 79.2% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. fetchRequests at internal/meter/anchor.go:160 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/meter/ -coverprofile=cover.out && go tool cover -func=cover.out | grep fetchRequests` to see the number move.
- This package's tests need Postgres (`docker compose up -d postgres`). `scripts/test-ci.sh` fails CI on a skipped test, so a test that silently skips is not a fix.

**Entry point:** `internal/meter/anchor.go`

---

## 85. test(collector): cover the untested branches of run

`complexity: low` · 100 points · area `workspace`

**What's wrong.** `go tool cover -func` reports **79.8%** for this unexported function at cmd/collector/main.go:68. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** run at cmd/collector/main.go:68 measures 79.8% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. run at cmd/collector/main.go:68 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./cmd/collector/ -coverprofile=cover.out && go tool cover -func=cover.out | grep run` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `cmd/collector/main.go`

---

## 86. test(indexer): cover the untested branches of applyChannelOpen

`complexity: low` · 100 points · area `indexer`

**What's wrong.** `go tool cover -func` reports **80%** for this unexported function at internal/indexer/channels.go:67. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** applyChannelOpen at internal/indexer/channels.go:67 measures 80% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. applyChannelOpen at internal/indexer/channels.go:67 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/indexer/ -coverprofile=cover.out && go tool cover -func=cover.out | grep applyChannelOpen` to see the number move.
- This package's tests need Postgres (`docker compose up -d postgres`). `scripts/test-ci.sh` fails CI on a skipped test, so a test that silently skips is not a fix.

**Entry point:** `internal/indexer/channels.go`

---

## 87. test(indexer): cover the untested branches of applyChannelWithdraw

`complexity: low` · 100 points · area `indexer`

**What's wrong.** `go tool cover -func` reports **80%** for this unexported function at internal/indexer/channels.go:147. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** applyChannelWithdraw at internal/indexer/channels.go:147 measures 80% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. applyChannelWithdraw at internal/indexer/channels.go:147 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/indexer/ -coverprofile=cover.out && go tool cover -func=cover.out | grep applyChannelWithdraw` to see the number move.
- This package's tests need Postgres (`docker compose up -d postgres`). `scripts/test-ci.sh` fails CI on a skipped test, so a test that silently skips is not a fix.

**Entry point:** `internal/indexer/channels.go`

---

## 88. test(meter): cover the untested branches of protocolFor

`complexity: low` · 100 points · area `meter`

**What's wrong.** `go tool cover -func` reports **80%** for this unexported function at internal/meter/anchor.go:57. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** protocolFor at internal/meter/anchor.go:57 measures 80% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. protocolFor at internal/meter/anchor.go:57 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/meter/ -coverprofile=cover.out && go tool cover -func=cover.out | grep protocolFor` to see the number move.
- This package's tests need Postgres (`docker compose up -d postgres`). `scripts/test-ci.sh` fails CI on a skipped test, so a test that silently skips is not a fix.

**Entry point:** `internal/meter/anchor.go`

---

## 89. test(meter): cover the untested branches of findOpenPeriod

`complexity: low` · 100 points · area `meter`

**What's wrong.** `go tool cover -func` reports **80%** for this unexported function at internal/meter/period.go:56. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** findOpenPeriod at internal/meter/period.go:56 measures 80% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. findOpenPeriod at internal/meter/period.go:56 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/meter/ -coverprofile=cover.out && go tool cover -func=cover.out | grep findOpenPeriod` to see the number move.
- This package's tests need Postgres (`docker compose up -d postgres`). `scripts/test-ci.sh` fails CI on a skipped test, so a test that silently skips is not a fix.

**Entry point:** `internal/meter/period.go`

---

## 90. test(stellar): cover the untested branches of DecodeChannelRefundEvent

`complexity: low` · 100 points · area `stellar` · `good first issue`

**What's wrong.** `go tool cover -func` reports **80%** for this exported function at internal/stellar/events.go:401. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** DecodeChannelRefundEvent at internal/stellar/events.go:401 measures 80% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. DecodeChannelRefundEvent at internal/stellar/events.go:401 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/stellar/ -coverprofile=cover.out && go tool cover -func=cover.out | grep DecodeChannelRefundEvent` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/stellar/events.go`

---

## 91. test(stellar): cover the untested branches of muxedAccount

`complexity: low` · 100 points · area `stellar` · `good first issue`

**What's wrong.** `go tool cover -func` reports **80%** for this unexported function at internal/stellar/invoke.go:538. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** muxedAccount at internal/stellar/invoke.go:538 measures 80% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. muxedAccount at internal/stellar/invoke.go:538 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/stellar/ -coverprofile=cover.out && go tool cover -func=cover.out | grep muxedAccount` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/stellar/invoke.go`

---

## 92. test(stellar): cover the untested branches of decodeAuthEntries

`complexity: low` · 100 points · area `stellar` · `good first issue`

**What's wrong.** `go tool cover -func` reports **80%** for this unexported function at internal/stellar/invoke.go:605. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** decodeAuthEntries at internal/stellar/invoke.go:605 measures 80% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. decodeAuthEntries at internal/stellar/invoke.go:605 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/stellar/ -coverprofile=cover.out && go tool cover -func=cover.out | grep decodeAuthEntries` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/stellar/invoke.go`

---

## 93. test(stellar): cover the untested branches of Latest

`complexity: low` · 100 points · area `stellar` · `good first issue`

**What's wrong.** `go tool cover -func` reports **80%** for this exported function at internal/stellar/pricebook.go:54. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** Latest at internal/stellar/pricebook.go:54 measures 80% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. Latest at internal/stellar/pricebook.go:54 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/stellar/ -coverprofile=cover.out && go tool cover -func=cover.out | grep Latest` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/stellar/pricebook.go`

---

## 94. test(stellar): cover the untested branches of GetTransaction

`complexity: low` · 100 points · area `stellar` · `good first issue`

**What's wrong.** `go tool cover -func` reports **80%** for this exported function at internal/stellar/rpc.go:370. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** GetTransaction at internal/stellar/rpc.go:370 measures 80% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. GetTransaction at internal/stellar/rpc.go:370 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/stellar/ -coverprofile=cover.out && go tool cover -func=cover.out | grep GetTransaction` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/stellar/rpc.go`

---

## 95. test(stellar): cover the untested branches of DecodePriceBookPublishEvent

`complexity: low` · 100 points · area `stellar` · `good first issue`

**What's wrong.** `go tool cover -func` reports **81.2%** for this exported function at internal/stellar/events.go:102. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** DecodePriceBookPublishEvent at internal/stellar/events.go:102 measures 81.2% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. DecodePriceBookPublishEvent at internal/stellar/events.go:102 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/stellar/ -coverprofile=cover.out && go tool cover -func=cover.out | grep DecodePriceBookPublishEvent` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/stellar/events.go`

---

## 96. test(stellar): cover the untested branches of DecodeStatementDisputeEvent

`complexity: low` · 100 points · area `stellar` · `good first issue`

**What's wrong.** `go tool cover -func` reports **81.2%** for this exported function at internal/stellar/events.go:201. The uncovered statements are the branches a test never drives, which in this repository are overwhelmingly the error returns — exactly what CLAUDE.md §8 requires be tested: “Every error path tested, not just happy paths.”

**Proposed fix.** DecodeStatementDisputeEvent at internal/stellar/events.go:201 measures 81.2% coverage. Cover the branches no test reaches — in this package that is almost always the error returns.

**Acceptance criteria**

1. DecodeStatementDisputeEvent at internal/stellar/events.go:201 reports materially higher coverage, and the before and after numbers appear in the PR description
2. Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one
3. Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8
4. No existing test is weakened or deleted to raise the number

**Guidance**

- Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.
- Run `go test ./internal/stellar/ -coverprofile=cover.out && go tool cover -func=cover.out | grep DecodeStatementDisputeEvent` to see the number move.
- Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.

**Entry point:** `internal/stellar/events.go`

---

