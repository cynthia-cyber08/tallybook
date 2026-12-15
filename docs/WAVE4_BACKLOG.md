<!-- GENERATED FILE - DO NOT EDIT BY HAND.
     Source of truth: docs/WAVE4_BACKLOG.json
     Regenerate with: python3 scripts/gen-wave-backlog.py  (or `make backlog`)
     Any hand edit here is lost on the next regeneration. -->

# Wave 4 backlog

**42 issues · 11700 points.**

| Tier | Label | Count | Points each | Subtotal |
|---|---|---:|---:|---:|
| high | `complexity: high` | 1 | 485 | 485 |
| medium | `complexity: medium` | 9 | 375 | 3375 |
| low | `complexity: low` | 32 | 245 | 7840 |
| **total** | | **42** | | **11700** |

Complexity uses this repository's existing `complexity: low|medium|high` labels (see `gh label list`); `trivial` in the wave brief maps to `low`. Grades describe real scope, per `MAINTAINER.md` section 2 — they are not adjusted to reach a point total.

`area` is taken from the commit scopes `CONTRIBUTING.md` already defines, since the repository has no `area:` labels. It appears in each issue body rather than as a label.

---

## 1. test(stellar): cover the one-way-channel bindings, which are entirely untested

`complexity: high` · 485 points · area `stellar`

**What's wrong.** `go tool cover -func` reports **0.0%** for all six functions in internal/stellar/channel.go: TopUp (:169), Settle (:185), Close (:200), CloseStart (:216), Refund (:228) and settleOrCloseArgs (:262). `Settle` is the call the settler makes to sweep earned revenue, and CLAUDE.md §1 states that unswept revenue is lost outright once the funder calls refund. These bindings target `one-way-channel`, which §4 requires be described as **unaudited** everywhere it appears — so this repository's own encoding of those calls is the only layer under our control, and none of it is exercised. A wrong argument order or a mis-encoded i128 here is a silent loss.

**Proposed fix.** Every state-changing binding on *Channel measures 0% coverage. Bring TopUp, Settle, Close, CloseStart, Refund and settleOrCloseArgs under test against recorded RPC responses, covering argument encoding, the success path and the decoded-contract-error path for each.

**Acceptance criteria**

1. All six functions in internal/stellar/channel.go report non-zero coverage
2. Each binding has a test asserting the exact encoded argument vector, not merely that no error occurred
3. Settle is covered for both a successful submission and a decoded contract error
4. Tests use recorded responses under testdata/stellar/ per CLAUDE.md §8; no live network call
5. The amount arguments are asserted as i128 across the full signed range, including a negative and the extremes

**Guidance**

- testdata/stellar/ already holds recorded responses for other bindings — follow that pattern rather than inventing fixtures.
- internal/stellar/registry_test.go shows how an existing binding is tested end to end; copy its shape.
- settleOrCloseArgs at :262 is shared by Settle and Close — cover it directly, since a bug there affects both.
- Do not call the live network: §8 permits mocking only the Soroban RPC boundary, with recorded responses.

---

## 2. test(collector): raise cmd/collector coverage above 85 percent

`complexity: medium` · 375 points · area `workspace`

**What's wrong.** `go test ./cmd/... -cover` reports **77.5% for cmd/collector**. The cmd packages are where §7's fail-fast-with-the-variable-named rule is actually enforced and where the daemons are wired together; an uncovered branch here is a binary that starts wrong or fails to shut down cleanly, which no internal package test catches. These were never measured until now.

**Proposed fix.** cmd/collector measures 77.5%. Cover the wiring the binary does at startup: configuration validation failures, dependency construction, signal handling and the shutdown path.

**Acceptance criteria**

1. `go test ./cmd/collector/ -cover` reports at least 85%
2. Every configuration validation failure path is covered and asserts the variable named in the message
3. The shutdown path is covered, including that in-flight work is allowed to finish
4. Before and after coverage numbers appear in the PR description

**Guidance**

- cmd/collector/main_test.go already holds the Postgres guard and setup; extend it rather than starting over.
- §7 requires a clear message naming the missing variable — assert on that, not merely that an error occurred.
- Keep the binary's observable behaviour unchanged; this is coverage, not a rework.

---

## 3. test(indexer): raise cmd/indexer coverage above 85 percent

`complexity: medium` · 375 points · area `workspace`

**What's wrong.** `go test ./cmd/... -cover` reports **66.1% for cmd/indexer**. The cmd packages are where §7's fail-fast-with-the-variable-named rule is actually enforced and where the daemons are wired together; an uncovered branch here is a binary that starts wrong or fails to shut down cleanly, which no internal package test catches. These were never measured until now.

**Proposed fix.** cmd/indexer measures 66.1%. Cover the wiring the binary does at startup: configuration validation failures, dependency construction, signal handling and the shutdown path.

**Acceptance criteria**

1. `go test ./cmd/indexer/ -cover` reports at least 85%
2. Every configuration validation failure path is covered and asserts the variable named in the message
3. The shutdown path is covered, including that in-flight work is allowed to finish
4. Before and after coverage numbers appear in the PR description

**Guidance**

- cmd/indexer/main_test.go already holds the Postgres guard and setup; extend it rather than starting over.
- §7 requires a clear message naming the missing variable — assert on that, not merely that an error occurred.
- Keep the binary's observable behaviour unchanged; this is coverage, not a rework.

---

## 4. test(settler): raise cmd/settler coverage above 85 percent

`complexity: medium` · 375 points · area `workspace`

**What's wrong.** `go test ./cmd/... -cover` reports **67.1% for cmd/settler**. The cmd packages are where §7's fail-fast-with-the-variable-named rule is actually enforced and where the daemons are wired together; an uncovered branch here is a binary that starts wrong or fails to shut down cleanly, which no internal package test catches. These were never measured until now.

**Proposed fix.** cmd/settler measures 67.1%. Cover the wiring the binary does at startup: configuration validation failures, dependency construction, signal handling and the shutdown path.

**Acceptance criteria**

1. `go test ./cmd/settler/ -cover` reports at least 85%
2. Every configuration validation failure path is covered and asserts the variable named in the message
3. The shutdown path is covered, including that in-flight work is allowed to finish
4. Before and after coverage numbers appear in the PR description

**Guidance**

- cmd/settler/main_test.go already holds the Postgres guard and setup; extend it rather than starting over.
- §7 requires a clear message naming the missing variable — assert on that, not merely that an error occurred.
- Keep the binary's observable behaviour unchanged; this is coverage, not a rework.

---

## 5. test(anchor): cover Run, the anchoring loop

`complexity: medium` · 375 points · area `anchor`

**What's wrong.** `go tool cover -func` reports **0.0% for Run** at internal/anchor/anchor.go:215. Every one of this repository's daemons has the same gap: the loop that actually does the work on a schedule is the one thing no test drives. CLAUDE.md §8 requires every I/O function to honour cancellation, and nothing demonstrates that these do. A loop that exits on the first error, or that ignores ctx.Done(), would look exactly like this in coverage.

**Proposed fix.** `Run` at internal/anchor/anchor.go:215 measures 0% coverage. Drive it with a cancellable context and a stubbed clock so one tick is observable, then assert it honours cancellation and survives a tick that returns an error.

**Acceptance criteria**

1. `Run` at internal/anchor/anchor.go:215 reports non-zero coverage
2. A test cancels the context and asserts Run returns promptly rather than waiting out its interval
3. A tick whose work returns an error is covered, asserting the loop continues rather than exiting
4. The test uses an injected interval or clock so it does not sleep for the real tick duration

**Guidance**

- Read internal/anchor/anchor.go around line 215 first: the loop's error handling is the behaviour worth pinning, not the happy tick.
- CONTRIBUTING's convention is a small interface for exactly what the package needs — inject the ticker rather than mocking time globally.
- Do not add a test that sleeps for the production interval; it will make the suite slow and flaky.

---

## 6. test(indexer): cover Run, the ingestion loop

`complexity: medium` · 375 points · area `indexer`

**What's wrong.** `go tool cover -func` reports **0.0% for Run** at internal/indexer/ingest.go:423. Every one of this repository's daemons has the same gap: the loop that actually does the work on a schedule is the one thing no test drives. CLAUDE.md §8 requires every I/O function to honour cancellation, and nothing demonstrates that these do. A loop that exits on the first error, or that ignores ctx.Done(), would look exactly like this in coverage.

**Proposed fix.** `Run` at internal/indexer/ingest.go:423 measures 0% coverage. Drive it with a cancellable context and a stubbed clock so one tick is observable, then assert it honours cancellation and survives a tick that returns an error.

**Acceptance criteria**

1. `Run` at internal/indexer/ingest.go:423 reports non-zero coverage
2. A test cancels the context and asserts Run returns promptly rather than waiting out its interval
3. A tick whose work returns an error is covered, asserting the loop continues rather than exiting
4. The test uses an injected interval or clock so it does not sleep for the real tick duration

**Guidance**

- Read internal/indexer/ingest.go around line 423 first: the loop's error handling is the behaviour worth pinning, not the happy tick.
- CONTRIBUTING's convention is a small interface for exactly what the package needs — inject the ticker rather than mocking time globally.
- Do not add a test that sleeps for the production interval; it will make the suite slow and flaky.

---

## 7. test(meter): cover Run, the period-closing loop

`complexity: medium` · 375 points · area `meter`

**What's wrong.** `go tool cover -func` reports **0.0% for Run** at internal/meter/period.go:355. Every one of this repository's daemons has the same gap: the loop that actually does the work on a schedule is the one thing no test drives. CLAUDE.md §8 requires every I/O function to honour cancellation, and nothing demonstrates that these do. A loop that exits on the first error, or that ignores ctx.Done(), would look exactly like this in coverage.

**Proposed fix.** `Run` at internal/meter/period.go:355 measures 0% coverage. Drive it with a cancellable context and a stubbed clock so one tick is observable, then assert it honours cancellation and survives a tick that returns an error.

**Acceptance criteria**

1. `Run` at internal/meter/period.go:355 reports non-zero coverage
2. A test cancels the context and asserts Run returns promptly rather than waiting out its interval
3. A tick whose work returns an error is covered, asserting the loop continues rather than exiting
4. The test uses an injected interval or clock so it does not sleep for the real tick duration

**Guidance**

- Read internal/meter/period.go around line 355 first: the loop's error handling is the behaviour worth pinning, not the happy tick.
- CONTRIBUTING's convention is a small interface for exactly what the package needs — inject the ticker rather than mocking time globally.
- Do not add a test that sleeps for the production interval; it will make the suite slow and flaky.

---

## 8. test(pricebook): cover Run, the schedule refresh loop

`complexity: medium` · 375 points · area `pricebook`

**What's wrong.** `go tool cover -func` reports **0.0% for Run** at internal/pricebook/pricebook.go:239. Every one of this repository's daemons has the same gap: the loop that actually does the work on a schedule is the one thing no test drives. CLAUDE.md §8 requires every I/O function to honour cancellation, and nothing demonstrates that these do. A loop that exits on the first error, or that ignores ctx.Done(), would look exactly like this in coverage.

**Proposed fix.** `Run` at internal/pricebook/pricebook.go:239 measures 0% coverage. Drive it with a cancellable context and a stubbed clock so one tick is observable, then assert it honours cancellation and survives a tick that returns an error.

**Acceptance criteria**

1. `Run` at internal/pricebook/pricebook.go:239 reports non-zero coverage
2. A test cancels the context and asserts Run returns promptly rather than waiting out its interval
3. A tick whose work returns an error is covered, asserting the loop continues rather than exiting
4. The test uses an injected interval or clock so it does not sleep for the real tick duration

**Guidance**

- Read internal/pricebook/pricebook.go around line 239 first: the loop's error handling is the behaviour worth pinning, not the happy tick.
- CONTRIBUTING's convention is a small interface for exactly what the package needs — inject the ticker rather than mocking time globally.
- Do not add a test that sleeps for the production interval; it will make the suite slow and flaky.

---

## 9. test(settle): cover Run, the settler tick loop

`complexity: medium` · 375 points · area `settle`

**What's wrong.** `go tool cover -func` reports **0.0% for Run** at internal/settle/daemon.go:184. Every one of this repository's daemons has the same gap: the loop that actually does the work on a schedule is the one thing no test drives. CLAUDE.md §8 requires every I/O function to honour cancellation, and nothing demonstrates that these do. A loop that exits on the first error, or that ignores ctx.Done(), would look exactly like this in coverage.

**Proposed fix.** `Run` at internal/settle/daemon.go:184 measures 0% coverage. Drive it with a cancellable context and a stubbed clock so one tick is observable, then assert it honours cancellation and survives a tick that returns an error.

**Acceptance criteria**

1. `Run` at internal/settle/daemon.go:184 reports non-zero coverage
2. A test cancels the context and asserts Run returns promptly rather than waiting out its interval
3. A tick whose work returns an error is covered, asserting the loop continues rather than exiting
4. The test uses an injected interval or clock so it does not sleep for the real tick duration

**Guidance**

- Read internal/settle/daemon.go around line 184 first: the loop's error handling is the behaviour worth pinning, not the happy tick.
- CONTRIBUTING's convention is a small interface for exactly what the package needs — inject the ticker rather than mocking time globally.
- Do not add a test that sleeps for the production interval; it will make the suite slow and flaky.

---

## 10. test(meter): cover BilledAmount

`complexity: low` · 245 points · area `meter` · `good first issue`

**What's wrong.** `go tool cover -func` reports **0.0% for BilledAmount** at internal/meter/anchor.go:336. CLAUDE.md §8 requires "every error path tested, not just happy paths"; this function has neither. It is small enough that the test is short, which is exactly why it has been passed over.

**Proposed fix.** `BilledAmount` at internal/meter/anchor.go:336 measures 0% coverage. Add a test covering its success path and each way it can fail.

**Acceptance criteria**

1. `BilledAmount` reports non-zero coverage
2. Both the success path and every error return are covered
3. Assertions check the returned value, not merely that no error occurred
4. `go test ./internal/meter/ -cover` improves

**Guidance**

- Read internal/meter/anchor.go:336 first; the error returns are the part worth pinning.
- internal/meter's existing tests show the house patterns — match them rather than inventing a style.
- If the function turns out to be unreachable in practice, a written finding saying so closes this instead.

**Entry point:** `internal/meter/anchor.go`

---

## 11. test(meter): cover DueForAnchoring

`complexity: low` · 245 points · area `meter` · `good first issue`

**What's wrong.** `go tool cover -func` reports **0.0% for DueForAnchoring** at internal/meter/anchor.go:390. CLAUDE.md §8 requires "every error path tested, not just happy paths"; this function has neither. It is small enough that the test is short, which is exactly why it has been passed over.

**Proposed fix.** `DueForAnchoring` at internal/meter/anchor.go:390 measures 0% coverage. Add a test covering its success path and each way it can fail.

**Acceptance criteria**

1. `DueForAnchoring` reports non-zero coverage
2. Both the success path and every error return are covered
3. Assertions check the returned value, not merely that no error occurred
4. `go test ./internal/meter/ -cover` improves

**Guidance**

- Read internal/meter/anchor.go:390 first; the error returns are the part worth pinning.
- internal/meter's existing tests show the house patterns — match them rather than inventing a style.
- If the function turns out to be unreachable in practice, a written finding saying so closes this instead.

**Entry point:** `internal/meter/anchor.go`

---

## 12. test(meter): cover UnresolvedAttempts

`complexity: low` · 245 points · area `meter` · `good first issue`

**What's wrong.** `go tool cover -func` reports **0.0% for UnresolvedAttempts** at internal/meter/anchor.go:429. CLAUDE.md §8 requires "every error path tested, not just happy paths"; this function has neither. It is small enough that the test is short, which is exactly why it has been passed over.

**Proposed fix.** `UnresolvedAttempts` at internal/meter/anchor.go:429 measures 0% coverage. Add a test covering its success path and each way it can fail.

**Acceptance criteria**

1. `UnresolvedAttempts` reports non-zero coverage
2. Both the success path and every error return are covered
3. Assertions check the returned value, not merely that no error occurred
4. `go test ./internal/meter/ -cover` improves

**Guidance**

- Read internal/meter/anchor.go:429 first; the error returns are the part worth pinning.
- internal/meter's existing tests show the house patterns — match them rather than inventing a style.
- If the function turns out to be unreachable in practice, a written finding saying so closes this instead.

**Entry point:** `internal/meter/anchor.go`

---

## 13. test(pricebook): cover TTL

`complexity: low` · 245 points · area `pricebook` · `good first issue`

**What's wrong.** `go tool cover -func` reports **0.0% for TTL** at internal/pricebook/pricebook.go:182. CLAUDE.md §8 requires "every error path tested, not just happy paths"; this function has neither. It is small enough that the test is short, which is exactly why it has been passed over.

**Proposed fix.** `TTL` at internal/pricebook/pricebook.go:182 measures 0% coverage. Add a test covering its success path and each way it can fail.

**Acceptance criteria**

1. `TTL` reports non-zero coverage
2. Both the success path and every error return are covered
3. Assertions check the returned value, not merely that no error occurred
4. `go test ./internal/pricebook/ -cover` improves

**Guidance**

- Read internal/pricebook/pricebook.go:182 first; the error returns are the part worth pinning.
- internal/pricebook's existing tests show the house patterns — match them rather than inventing a style.
- If the function turns out to be unreachable in practice, a written finding saying so closes this instead.

**Entry point:** `internal/pricebook/pricebook.go`

---

## 14. test(pricebook): cover operators

`complexity: low` · 245 points · area `pricebook` · `good first issue`

**What's wrong.** `go tool cover -func` reports **0.0% for operators** at internal/pricebook/pricebook.go:258. CLAUDE.md §8 requires "every error path tested, not just happy paths"; this function has neither. It is small enough that the test is short, which is exactly why it has been passed over.

**Proposed fix.** `operators` at internal/pricebook/pricebook.go:258 measures 0% coverage. Add a test covering its success path and each way it can fail.

**Acceptance criteria**

1. `operators` reports non-zero coverage
2. Both the success path and every error return are covered
3. Assertions check the returned value, not merely that no error occurred
4. `go test ./internal/pricebook/ -cover` improves

**Guidance**

- Read internal/pricebook/pricebook.go:258 first; the error returns are the part worth pinning.
- internal/pricebook's existing tests show the house patterns — match them rather than inventing a style.
- If the function turns out to be unreachable in practice, a written finding saying so closes this instead.

**Entry point:** `internal/pricebook/pricebook.go`

---

## 15. test(settle): cover defaultJitter

`complexity: low` · 245 points · area `settle` · `good first issue`

**What's wrong.** `go tool cover -func` reports **0.0% for defaultJitter** at internal/settle/retry.go:80. CLAUDE.md §8 requires "every error path tested, not just happy paths"; this function has neither. It is small enough that the test is short, which is exactly why it has been passed over.

**Proposed fix.** `defaultJitter` at internal/settle/retry.go:80 measures 0% coverage. Add a test covering its success path and each way it can fail.

**Acceptance criteria**

1. `defaultJitter` reports non-zero coverage
2. Both the success path and every error return are covered
3. Assertions check the returned value, not merely that no error occurred
4. `go test ./internal/settle/ -cover` improves

**Guidance**

- Read internal/settle/retry.go:80 first; the error returns are the part worth pinning.
- internal/settle's existing tests show the house patterns — match them rather than inventing a style.
- If the function turns out to be unreachable in practice, a written finding saying so closes this instead.

**Entry point:** `internal/settle/retry.go`

---

## 16. test(settle): cover realSleep

`complexity: low` · 245 points · area `settle` · `good first issue`

**What's wrong.** `go tool cover -func` reports **0.0% for realSleep** at internal/settle/retry.go:88. CLAUDE.md §8 requires "every error path tested, not just happy paths"; this function has neither. It is small enough that the test is short, which is exactly why it has been passed over.

**Proposed fix.** `realSleep` at internal/settle/retry.go:88 measures 0% coverage. Add a test covering its success path and each way it can fail.

**Acceptance criteria**

1. `realSleep` reports non-zero coverage
2. Both the success path and every error return are covered
3. Assertions check the returned value, not merely that no error occurred
4. `go test ./internal/settle/ -cover` improves

**Guidance**

- Read internal/settle/retry.go:88 first; the error returns are the part worth pinning.
- internal/settle's existing tests show the house patterns — match them rather than inventing a style.
- If the function turns out to be unreachable in practice, a written finding saying so closes this instead.

**Entry point:** `internal/settle/retry.go`

---

## 17. test(stellar): cover ExtendStatementTTL

`complexity: low` · 245 points · area `stellar` · `good first issue`

**What's wrong.** `go tool cover -func` reports **0.0% for ExtendStatementTTL** at internal/stellar/registry.go:264. CLAUDE.md §8 requires "every error path tested, not just happy paths"; this function has neither. It is small enough that the test is short, which is exactly why it has been passed over.

**Proposed fix.** `ExtendStatementTTL` at internal/stellar/registry.go:264 measures 0% coverage. Add a test covering its success path and each way it can fail.

**Acceptance criteria**

1. `ExtendStatementTTL` reports non-zero coverage
2. Both the success path and every error return are covered
3. Assertions check the returned value, not merely that no error occurred
4. `go test ./internal/stellar/ -cover` improves

**Guidance**

- Read internal/stellar/registry.go:264 first; the error returns are the part worth pinning.
- internal/stellar's existing tests show the house patterns — match them rather than inventing a style.
- If the function turns out to be unreachable in practice, a written finding saying so closes this instead.

**Entry point:** `internal/stellar/registry.go`

---

## 18. docs(stellar): add a runnable example for Channel.To

`complexity: low` · 245 points · area `stellar` · `good first issue`

**What's wrong.** `Channel.To` is exported from `internal/stellar` at internal/stellar/channel.go:73 (`func (c *Channel) To(ctx context.Context) (string, error)`) and has no example. The repository has **zero** `Example` functions across all 239 exported identifiers, so `go doc` shows signatures and prose but never one executable call. It takes a `context.Context` and performs I/O, so a runnable example would need a live Postgres or Soroban endpoint. A compile-only example still documents the call shape and still breaks the build if the signature changes, which is the part worth protecting.

**Proposed fix.** Add `ExampleChannel_To` for `Channel.To` (internal/stellar/channel.go:73, a method on `Channel`), which is compile-checked against the package's existing test stubs rather than a live dependency, with a comment stating why no `// Output:` is asserted.

**Acceptance criteria**

1. `ExampleChannel_To` exists in `internal/stellar/channel_test.go` and compiles as part of the package's tests
2. It uses the stubs already defined in the package's tests and opens no real network or database connection
3. It constructs its context explicitly with a timeout, per CLAUDE.md §8
4. It carries a comment explaining why no `// Output:` is asserted, so the omission is deliberate
5. `go test ./internal/stellar/...` passes without Postgres running

**Guidance**

- The declaration is at internal/stellar/channel.go:73 — read its doc comment first. This repository uses doc comments to record design decisions, and the example should agree with what is there rather than restate it.
- `internal/stellar/channel_test.go` already tests this file — add the example there, or in a sibling `example_test.go` in the same package. `go test` only runs `Example*` functions that live alongside the package's other tests.
- The name must be exactly `ExampleChannel_To` — Go attaches an example to a method only via the `ExampleType_Method` form. Naming it `ExampleTo` would silently document the package instead of `Channel.To`.

**Entry point:** `internal/stellar/channel.go`

---

## 19. docs(stellar): add a runnable example for Channel.Token

`complexity: low` · 245 points · area `stellar` · `good first issue`

**What's wrong.** `Channel.Token` is exported from `internal/stellar` at internal/stellar/channel.go:63 (`func (c *Channel) Token(ctx context.Context) (string, error)`) and has no example. The repository has **zero** `Example` functions across all 239 exported identifiers, so `go doc` shows signatures and prose but never one executable call. It takes a `context.Context` and performs I/O, so a runnable example would need a live Postgres or Soroban endpoint. A compile-only example still documents the call shape and still breaks the build if the signature changes, which is the part worth protecting.

**Proposed fix.** Add `ExampleChannel_Token` for `Channel.Token` (internal/stellar/channel.go:63, a method on `Channel`), which is compile-checked against the package's existing test stubs rather than a live dependency, with a comment stating why no `// Output:` is asserted.

**Acceptance criteria**

1. `ExampleChannel_Token` exists in `internal/stellar/channel_test.go` and compiles as part of the package's tests
2. It uses the stubs already defined in the package's tests and opens no real network or database connection
3. It constructs its context explicitly with a timeout, per CLAUDE.md §8
4. It carries a comment explaining why no `// Output:` is asserted, so the omission is deliberate
5. `go test ./internal/stellar/...` passes without Postgres running

**Guidance**

- The declaration is at internal/stellar/channel.go:63 — read its doc comment first. This repository uses doc comments to record design decisions, and the example should agree with what is there rather than restate it.
- `internal/stellar/channel_test.go` already tests this file — add the example there, or in a sibling `example_test.go` in the same package. `go test` only runs `Example*` functions that live alongside the package's other tests.
- The name must be exactly `ExampleChannel_Token` — Go attaches an example to a method only via the `ExampleType_Method` form. Naming it `ExampleToken` would silently document the package instead of `Channel.Token`.

**Entry point:** `internal/stellar/channel.go`

---

## 20. docs(stellar): add a runnable example for Channel.TopUp

`complexity: low` · 245 points · area `stellar` · `good first issue`

**What's wrong.** `Channel.TopUp` is exported from `internal/stellar` at internal/stellar/channel.go:169 (`func (c *Channel) TopUp(ctx context.Context, signer *keypair.Full, amount *big.Int) (string, error)`) and has no example. The repository has **zero** `Example` functions across all 239 exported identifiers, so `go doc` shows signatures and prose but never one executable call. It takes a `context.Context` and performs I/O, so a runnable example would need a live Postgres or Soroban endpoint. A compile-only example still documents the call shape and still breaks the build if the signature changes, which is the part worth protecting.

**Proposed fix.** Add `ExampleChannel_TopUp` for `Channel.TopUp` (internal/stellar/channel.go:169, a method on `Channel`), which is compile-checked against the package's existing test stubs rather than a live dependency, with a comment stating why no `// Output:` is asserted.

**Acceptance criteria**

1. `ExampleChannel_TopUp` exists in `internal/stellar/channel_test.go` and compiles as part of the package's tests
2. It uses the stubs already defined in the package's tests and opens no real network or database connection
3. It constructs its context explicitly with a timeout, per CLAUDE.md §8
4. It carries a comment explaining why no `// Output:` is asserted, so the omission is deliberate
5. `go test ./internal/stellar/...` passes without Postgres running

**Guidance**

- The declaration is at internal/stellar/channel.go:169 — read its doc comment first. This repository uses doc comments to record design decisions, and the example should agree with what is there rather than restate it.
- `internal/stellar/channel_test.go` already tests this file — add the example there, or in a sibling `example_test.go` in the same package. `go test` only runs `Example*` functions that live alongside the package's other tests.
- The name must be exactly `ExampleChannel_TopUp` — Go attaches an example to a method only via the `ExampleType_Method` form. Naming it `ExampleTopUp` would silently document the package instead of `Channel.TopUp`.

**Entry point:** `internal/stellar/channel.go`

---

## 21. docs(stellar): add a runnable example for Channel.Withdrawn

`complexity: low` · 245 points · area `stellar` · `good first issue`

**What's wrong.** `Channel.Withdrawn` is exported from `internal/stellar` at internal/stellar/channel.go:104 (`func (c *Channel) Withdrawn(ctx context.Context) (*big.Int, error)`) and has no example. The repository has **zero** `Example` functions across all 239 exported identifiers, so `go doc` shows signatures and prose but never one executable call. It takes a `context.Context` and performs I/O, so a runnable example would need a live Postgres or Soroban endpoint. A compile-only example still documents the call shape and still breaks the build if the signature changes, which is the part worth protecting.

**Proposed fix.** Add `ExampleChannel_Withdrawn` for `Channel.Withdrawn` (internal/stellar/channel.go:104, a method on `Channel`), which is compile-checked against the package's existing test stubs rather than a live dependency, with a comment stating why no `// Output:` is asserted.

**Acceptance criteria**

1. `ExampleChannel_Withdrawn` exists in `internal/stellar/channel_test.go` and compiles as part of the package's tests
2. It uses the stubs already defined in the package's tests and opens no real network or database connection
3. It constructs its context explicitly with a timeout, per CLAUDE.md §8
4. It carries a comment explaining why no `// Output:` is asserted, so the omission is deliberate
5. `go test ./internal/stellar/...` passes without Postgres running

**Guidance**

- The declaration is at internal/stellar/channel.go:104 — read its doc comment first. This repository uses doc comments to record design decisions, and the example should agree with what is there rather than restate it.
- `internal/stellar/channel_test.go` already tests this file — add the example there, or in a sibling `example_test.go` in the same package. `go test` only runs `Example*` functions that live alongside the package's other tests.
- The name must be exactly `ExampleChannel_Withdrawn` — Go attaches an example to a method only via the `ExampleType_Method` form. Naming it `ExampleWithdrawn` would silently document the package instead of `Channel.Withdrawn`.

**Entry point:** `internal/stellar/channel.go`

---

## 22. docs(stellar): add a runnable example for Client.GetEvents

`complexity: low` · 245 points · area `stellar` · `good first issue`

**What's wrong.** `Client.GetEvents` is exported from `internal/stellar` at internal/stellar/rpc.go:191 (`func (c *Client) GetEvents(ctx context.Context, params GetEventsParams) (*GetEventsResult, error)`) and has no example. The repository has **zero** `Example` functions across all 239 exported identifiers, so `go doc` shows signatures and prose but never one executable call. It takes a `context.Context` and performs I/O, so a runnable example would need a live Postgres or Soroban endpoint. A compile-only example still documents the call shape and still breaks the build if the signature changes, which is the part worth protecting.

**Proposed fix.** Add `ExampleClient_GetEvents` for `Client.GetEvents` (internal/stellar/rpc.go:191, a method on `Client`), which is compile-checked against the package's existing test stubs rather than a live dependency, with a comment stating why no `// Output:` is asserted.

**Acceptance criteria**

1. `ExampleClient_GetEvents` exists in `internal/stellar/rpc_test.go` and compiles as part of the package's tests
2. It uses the stubs already defined in the package's tests and opens no real network or database connection
3. It constructs its context explicitly with a timeout, per CLAUDE.md §8
4. It carries a comment explaining why no `// Output:` is asserted, so the omission is deliberate
5. `go test ./internal/stellar/...` passes without Postgres running

**Guidance**

- The declaration is at internal/stellar/rpc.go:191 — read its doc comment first. This repository uses doc comments to record design decisions, and the example should agree with what is there rather than restate it.
- `internal/stellar/rpc_test.go` already tests this file — add the example there, or in a sibling `example_test.go` in the same package. `go test` only runs `Example*` functions that live alongside the package's other tests.
- The name must be exactly `ExampleClient_GetEvents` — Go attaches an example to a method only via the `ExampleType_Method` form. Naming it `ExampleGetEvents` would silently document the package instead of `Client.GetEvents`.

**Entry point:** `internal/stellar/rpc.go`

---

## 23. docs(stellar): add a runnable example for Client.GetLatestLedger

`complexity: low` · 245 points · area `stellar` · `good first issue`

**What's wrong.** `Client.GetLatestLedger` is exported from `internal/stellar` at internal/stellar/rpc.go:130 (`func (c *Client) GetLatestLedger(ctx context.Context) (*GetLatestLedgerResult, error)`) and has no example. The repository has **zero** `Example` functions across all 239 exported identifiers, so `go doc` shows signatures and prose but never one executable call. It takes a `context.Context` and performs I/O, so a runnable example would need a live Postgres or Soroban endpoint. A compile-only example still documents the call shape and still breaks the build if the signature changes, which is the part worth protecting.

**Proposed fix.** Add `ExampleClient_GetLatestLedger` for `Client.GetLatestLedger` (internal/stellar/rpc.go:130, a method on `Client`), which is compile-checked against the package's existing test stubs rather than a live dependency, with a comment stating why no `// Output:` is asserted.

**Acceptance criteria**

1. `ExampleClient_GetLatestLedger` exists in `internal/stellar/rpc_test.go` and compiles as part of the package's tests
2. It uses the stubs already defined in the package's tests and opens no real network or database connection
3. It constructs its context explicitly with a timeout, per CLAUDE.md §8
4. It carries a comment explaining why no `// Output:` is asserted, so the omission is deliberate
5. `go test ./internal/stellar/...` passes without Postgres running

**Guidance**

- The declaration is at internal/stellar/rpc.go:130 — read its doc comment first. This repository uses doc comments to record design decisions, and the example should agree with what is there rather than restate it.
- `internal/stellar/rpc_test.go` already tests this file — add the example there, or in a sibling `example_test.go` in the same package. `go test` only runs `Example*` functions that live alongside the package's other tests.
- The name must be exactly `ExampleClient_GetLatestLedger` — Go attaches an example to a method only via the `ExampleType_Method` form. Naming it `ExampleGetLatestLedger` would silently document the package instead of `Client.GetLatestLedger`.

**Entry point:** `internal/stellar/rpc.go`

---

## 24. docs(stellar): add a runnable example for Client.GetLedgerEntries

`complexity: low` · 245 points · area `stellar` · `good first issue`

**What's wrong.** `Client.GetLedgerEntries` is exported from `internal/stellar` at internal/stellar/rpc.go:216 (`func (c *Client) GetLedgerEntries(ctx context.Context, keys []string) (*GetLedgerEntriesResult, error)`) and has no example. The repository has **zero** `Example` functions across all 239 exported identifiers, so `go doc` shows signatures and prose but never one executable call. It takes a `context.Context` and performs I/O, so a runnable example would need a live Postgres or Soroban endpoint. A compile-only example still documents the call shape and still breaks the build if the signature changes, which is the part worth protecting.

**Proposed fix.** Add `ExampleClient_GetLedgerEntries` for `Client.GetLedgerEntries` (internal/stellar/rpc.go:216, a method on `Client`), which is compile-checked against the package's existing test stubs rather than a live dependency, with a comment stating why no `// Output:` is asserted.

**Acceptance criteria**

1. `ExampleClient_GetLedgerEntries` exists in `internal/stellar/rpc_test.go` and compiles as part of the package's tests
2. It uses the stubs already defined in the package's tests and opens no real network or database connection
3. It constructs its context explicitly with a timeout, per CLAUDE.md §8
4. It carries a comment explaining why no `// Output:` is asserted, so the omission is deliberate
5. `go test ./internal/stellar/...` passes without Postgres running

**Guidance**

- The declaration is at internal/stellar/rpc.go:216 — read its doc comment first. This repository uses doc comments to record design decisions, and the example should agree with what is there rather than restate it.
- `internal/stellar/rpc_test.go` already tests this file — add the example there, or in a sibling `example_test.go` in the same package. `go test` only runs `Example*` functions that live alongside the package's other tests.
- The name must be exactly `ExampleClient_GetLedgerEntries` — Go attaches an example to a method only via the `ExampleType_Method` form. Naming it `ExampleGetLedgerEntries` would silently document the package instead of `Client.GetLedgerEntries`.

**Entry point:** `internal/stellar/rpc.go`

---

## 25. docs(stellar): add a runnable example for Client.GetTransaction

`complexity: low` · 245 points · area `stellar` · `good first issue`

**What's wrong.** `Client.GetTransaction` is exported from `internal/stellar` at internal/stellar/rpc.go:370 (`func (c *Client) GetTransaction(ctx context.Context, hash string) (*GetTransactionResult, error)`) and has no example. The repository has **zero** `Example` functions across all 239 exported identifiers, so `go doc` shows signatures and prose but never one executable call. It takes a `context.Context` and performs I/O, so a runnable example would need a live Postgres or Soroban endpoint. A compile-only example still documents the call shape and still breaks the build if the signature changes, which is the part worth protecting.

**Proposed fix.** Add `ExampleClient_GetTransaction` for `Client.GetTransaction` (internal/stellar/rpc.go:370, a method on `Client`), which is compile-checked against the package's existing test stubs rather than a live dependency, with a comment stating why no `// Output:` is asserted.

**Acceptance criteria**

1. `ExampleClient_GetTransaction` exists in `internal/stellar/rpc_test.go` and compiles as part of the package's tests
2. It uses the stubs already defined in the package's tests and opens no real network or database connection
3. It constructs its context explicitly with a timeout, per CLAUDE.md §8
4. It carries a comment explaining why no `// Output:` is asserted, so the omission is deliberate
5. `go test ./internal/stellar/...` passes without Postgres running

**Guidance**

- The declaration is at internal/stellar/rpc.go:370 — read its doc comment first. This repository uses doc comments to record design decisions, and the example should agree with what is there rather than restate it.
- `internal/stellar/rpc_test.go` already tests this file — add the example there, or in a sibling `example_test.go` in the same package. `go test` only runs `Example*` functions that live alongside the package's other tests.
- The name must be exactly `ExampleClient_GetTransaction` — Go attaches an example to a method only via the `ExampleType_Method` form. Naming it `ExampleGetTransaction` would silently document the package instead of `Client.GetTransaction`.

**Entry point:** `internal/stellar/rpc.go`

---

## 26. docs(stellar): add a runnable example for Client.SendTransaction

`complexity: low` · 245 points · area `stellar` · `good first issue`

**What's wrong.** `Client.SendTransaction` is exported from `internal/stellar` at internal/stellar/rpc.go:320 (`func (c *Client) SendTransaction(ctx context.Context, transactionXDR string) (*SendTransactionResult, error)`) and has no example. The repository has **zero** `Example` functions across all 239 exported identifiers, so `go doc` shows signatures and prose but never one executable call. It takes a `context.Context` and performs I/O, so a runnable example would need a live Postgres or Soroban endpoint. A compile-only example still documents the call shape and still breaks the build if the signature changes, which is the part worth protecting.

**Proposed fix.** Add `ExampleClient_SendTransaction` for `Client.SendTransaction` (internal/stellar/rpc.go:320, a method on `Client`), which is compile-checked against the package's existing test stubs rather than a live dependency, with a comment stating why no `// Output:` is asserted.

**Acceptance criteria**

1. `ExampleClient_SendTransaction` exists in `internal/stellar/rpc_test.go` and compiles as part of the package's tests
2. It uses the stubs already defined in the package's tests and opens no real network or database connection
3. It constructs its context explicitly with a timeout, per CLAUDE.md §8
4. It carries a comment explaining why no `// Output:` is asserted, so the omission is deliberate
5. `go test ./internal/stellar/...` passes without Postgres running

**Guidance**

- The declaration is at internal/stellar/rpc.go:320 — read its doc comment first. This repository uses doc comments to record design decisions, and the example should agree with what is there rather than restate it.
- `internal/stellar/rpc_test.go` already tests this file — add the example there, or in a sibling `example_test.go` in the same package. `go test` only runs `Example*` functions that live alongside the package's other tests.
- The name must be exactly `ExampleClient_SendTransaction` — Go attaches an example to a method only via the `ExampleType_Method` form. Naming it `ExampleSendTransaction` would silently document the package instead of `Client.SendTransaction`.

**Entry point:** `internal/stellar/rpc.go`

---

## 27. docs(stellar): add a runnable example for Client.SimulateTransaction

`complexity: low` · 245 points · area `stellar` · `good first issue`

**What's wrong.** `Client.SimulateTransaction` is exported from `internal/stellar` at internal/stellar/rpc.go:290 (`func (c *Client) SimulateTransaction(ctx context.Context, params SimulateTransactionParams) (*SimulateTransactionResult, error)`) and has no example. The repository has **zero** `Example` functions across all 239 exported identifiers, so `go doc` shows signatures and prose but never one executable call. It takes a `context.Context` and performs I/O, so a runnable example would need a live Postgres or Soroban endpoint. A compile-only example still documents the call shape and still breaks the build if the signature changes, which is the part worth protecting.

**Proposed fix.** Add `ExampleClient_SimulateTransaction` for `Client.SimulateTransaction` (internal/stellar/rpc.go:290, a method on `Client`), which is compile-checked against the package's existing test stubs rather than a live dependency, with a comment stating why no `// Output:` is asserted.

**Acceptance criteria**

1. `ExampleClient_SimulateTransaction` exists in `internal/stellar/rpc_test.go` and compiles as part of the package's tests
2. It uses the stubs already defined in the package's tests and opens no real network or database connection
3. It constructs its context explicitly with a timeout, per CLAUDE.md §8
4. It carries a comment explaining why no `// Output:` is asserted, so the omission is deliberate
5. `go test ./internal/stellar/...` passes without Postgres running

**Guidance**

- The declaration is at internal/stellar/rpc.go:290 — read its doc comment first. This repository uses doc comments to record design decisions, and the example should agree with what is there rather than restate it.
- `internal/stellar/rpc_test.go` already tests this file — add the example there, or in a sibling `example_test.go` in the same package. `go test` only runs `Example*` functions that live alongside the package's other tests.
- The name must be exactly `ExampleClient_SimulateTransaction` — Go attaches an example to a method only via the `ExampleType_Method` form. Naming it `ExampleSimulateTransaction` would silently document the package instead of `Client.SimulateTransaction`.

**Entry point:** `internal/stellar/rpc.go`

---

## 28. docs(stellar): add a runnable example for InvokeAndSubmit

`complexity: low` · 245 points · area `stellar` · `good first issue`

**What's wrong.** `InvokeAndSubmit` is exported from `internal/stellar` at internal/stellar/invoke.go:108 (`func InvokeAndSubmit(ctx context.Context, client *Client, networkPassphrase string, signer *keypair.Full, contractID, function string, args []xdr.ScVal) (xdr.ScVal, string, error)`) and has no example. The repository has **zero** `Example` functions across all 239 exported identifiers, so `go doc` shows signatures and prose but never one executable call. It takes a `context.Context` and performs I/O, so a runnable example would need a live Postgres or Soroban endpoint. A compile-only example still documents the call shape and still breaks the build if the signature changes, which is the part worth protecting.

**Proposed fix.** Add `ExampleInvokeAndSubmit` for `InvokeAndSubmit` (internal/stellar/invoke.go:108), which is compile-checked against the package's existing test stubs rather than a live dependency, with a comment stating why no `// Output:` is asserted.

**Acceptance criteria**

1. `ExampleInvokeAndSubmit` exists in `internal/stellar/invoke_test.go` and compiles as part of the package's tests
2. It uses the stubs already defined in the package's tests and opens no real network or database connection
3. It constructs its context explicitly with a timeout, per CLAUDE.md §8
4. It carries a comment explaining why no `// Output:` is asserted, so the omission is deliberate
5. `go test ./internal/stellar/...` passes without Postgres running

**Guidance**

- The declaration is at internal/stellar/invoke.go:108 — read its doc comment first. This repository uses doc comments to record design decisions, and the example should agree with what is there rather than restate it.
- `internal/stellar/invoke_test.go` already tests this file — add the example there, or in a sibling `example_test.go` in the same package. `go test` only runs `Example*` functions that live alongside the package's other tests.
- Reuse the stubs the package's tests already define; the narrow interfaces exist precisely so this works without a live endpoint.

**Entry point:** `internal/stellar/invoke.go`

---

## 29. docs(stellar): add a runnable example for PriceBook.GetVersion

`complexity: low` · 245 points · area `stellar` · `good first issue`

**What's wrong.** `PriceBook.GetVersion` is exported from `internal/stellar` at internal/stellar/pricebook.go:89 (`func (p *PriceBook) GetVersion(ctx context.Context, operator string, version uint32) (*PriceBookVersion, error)`) and has no example. The repository has **zero** `Example` functions across all 239 exported identifiers, so `go doc` shows signatures and prose but never one executable call. It takes a `context.Context` and performs I/O, so a runnable example would need a live Postgres or Soroban endpoint. A compile-only example still documents the call shape and still breaks the build if the signature changes, which is the part worth protecting.

**Proposed fix.** Add `ExamplePriceBook_GetVersion` for `PriceBook.GetVersion` (internal/stellar/pricebook.go:89, a method on `PriceBook`), which is compile-checked against the package's existing test stubs rather than a live dependency, with a comment stating why no `// Output:` is asserted.

**Acceptance criteria**

1. `ExamplePriceBook_GetVersion` exists in `internal/stellar/pricebook_test.go` and compiles as part of the package's tests
2. It uses the stubs already defined in the package's tests and opens no real network or database connection
3. It constructs its context explicitly with a timeout, per CLAUDE.md §8
4. It carries a comment explaining why no `// Output:` is asserted, so the omission is deliberate
5. `go test ./internal/stellar/...` passes without Postgres running

**Guidance**

- The declaration is at internal/stellar/pricebook.go:89 — read its doc comment first. This repository uses doc comments to record design decisions, and the example should agree with what is there rather than restate it.
- `internal/stellar/pricebook_test.go` already tests this file — add the example there, or in a sibling `example_test.go` in the same package. `go test` only runs `Example*` functions that live alongside the package's other tests.
- The name must be exactly `ExamplePriceBook_GetVersion` — Go attaches an example to a method only via the `ExampleType_Method` form. Naming it `ExampleGetVersion` would silently document the package instead of `PriceBook.GetVersion`.

**Entry point:** `internal/stellar/pricebook.go`

---

## 30. docs(stellar): add a runnable example for PriceBook.Latest

`complexity: low` · 245 points · area `stellar` · `good first issue`

**What's wrong.** `PriceBook.Latest` is exported from `internal/stellar` at internal/stellar/pricebook.go:54 (`func (p *PriceBook) Latest(ctx context.Context, operator string) (uint32, error)`) and has no example. The repository has **zero** `Example` functions across all 239 exported identifiers, so `go doc` shows signatures and prose but never one executable call. It takes a `context.Context` and performs I/O, so a runnable example would need a live Postgres or Soroban endpoint. A compile-only example still documents the call shape and still breaks the build if the signature changes, which is the part worth protecting.

**Proposed fix.** Add `ExamplePriceBook_Latest` for `PriceBook.Latest` (internal/stellar/pricebook.go:54, a method on `PriceBook`), which is compile-checked against the package's existing test stubs rather than a live dependency, with a comment stating why no `// Output:` is asserted.

**Acceptance criteria**

1. `ExamplePriceBook_Latest` exists in `internal/stellar/pricebook_test.go` and compiles as part of the package's tests
2. It uses the stubs already defined in the package's tests and opens no real network or database connection
3. It constructs its context explicitly with a timeout, per CLAUDE.md §8
4. It carries a comment explaining why no `// Output:` is asserted, so the omission is deliberate
5. `go test ./internal/stellar/...` passes without Postgres running

**Guidance**

- The declaration is at internal/stellar/pricebook.go:54 — read its doc comment first. This repository uses doc comments to record design decisions, and the example should agree with what is there rather than restate it.
- `internal/stellar/pricebook_test.go` already tests this file — add the example there, or in a sibling `example_test.go` in the same package. `go test` only runs `Example*` functions that live alongside the package's other tests.
- The name must be exactly `ExamplePriceBook_Latest` — Go attaches an example to a method only via the `ExampleType_Method` form. Naming it `ExampleLatest` would silently document the package instead of `PriceBook.Latest`.

**Entry point:** `internal/stellar/pricebook.go`

---

## 31. docs(stellar): add a runnable example for PriceBook.Publish

`complexity: low` · 245 points · area `stellar` · `good first issue`

**What's wrong.** `PriceBook.Publish` is exported from `internal/stellar` at internal/stellar/pricebook.go:111 (`func (p *PriceBook) Publish(ctx context.Context, signer *keypair.Full, scheduleHash [32]byte, uri string, effectiveLedger uint32) (uint32, string, error)`) and has no example. The repository has **zero** `Example` functions across all 239 exported identifiers, so `go doc` shows signatures and prose but never one executable call. It takes a `context.Context` and performs I/O, so a runnable example would need a live Postgres or Soroban endpoint. A compile-only example still documents the call shape and still breaks the build if the signature changes, which is the part worth protecting.

**Proposed fix.** Add `ExamplePriceBook_Publish` for `PriceBook.Publish` (internal/stellar/pricebook.go:111, a method on `PriceBook`), which is compile-checked against the package's existing test stubs rather than a live dependency, with a comment stating why no `// Output:` is asserted.

**Acceptance criteria**

1. `ExamplePriceBook_Publish` exists in `internal/stellar/pricebook_test.go` and compiles as part of the package's tests
2. It uses the stubs already defined in the package's tests and opens no real network or database connection
3. It constructs its context explicitly with a timeout, per CLAUDE.md §8
4. It carries a comment explaining why no `// Output:` is asserted, so the omission is deliberate
5. `go test ./internal/stellar/...` passes without Postgres running

**Guidance**

- The declaration is at internal/stellar/pricebook.go:111 — read its doc comment first. This repository uses doc comments to record design decisions, and the example should agree with what is there rather than restate it.
- `internal/stellar/pricebook_test.go` already tests this file — add the example there, or in a sibling `example_test.go` in the same package. `go test` only runs `Example*` functions that live alongside the package's other tests.
- The name must be exactly `ExamplePriceBook_Publish` — Go attaches an example to a method only via the `ExampleType_Method` form. Naming it `ExamplePublish` would silently document the package instead of `PriceBook.Publish`.

**Entry point:** `internal/stellar/pricebook.go`

---

## 32. docs(stellar): add a runnable example for PriceBook.VersionAt

`complexity: low` · 245 points · area `stellar` · `good first issue`

**What's wrong.** `PriceBook.VersionAt` is exported from `internal/stellar` at internal/stellar/pricebook.go:71 (`func (p *PriceBook) VersionAt(ctx context.Context, operator string, ledger uint32) (uint32, error)`) and has no example. The repository has **zero** `Example` functions across all 239 exported identifiers, so `go doc` shows signatures and prose but never one executable call. It takes a `context.Context` and performs I/O, so a runnable example would need a live Postgres or Soroban endpoint. A compile-only example still documents the call shape and still breaks the build if the signature changes, which is the part worth protecting.

**Proposed fix.** Add `ExamplePriceBook_VersionAt` for `PriceBook.VersionAt` (internal/stellar/pricebook.go:71, a method on `PriceBook`), which is compile-checked against the package's existing test stubs rather than a live dependency, with a comment stating why no `// Output:` is asserted.

**Acceptance criteria**

1. `ExamplePriceBook_VersionAt` exists in `internal/stellar/pricebook_test.go` and compiles as part of the package's tests
2. It uses the stubs already defined in the package's tests and opens no real network or database connection
3. It constructs its context explicitly with a timeout, per CLAUDE.md §8
4. It carries a comment explaining why no `// Output:` is asserted, so the omission is deliberate
5. `go test ./internal/stellar/...` passes without Postgres running

**Guidance**

- The declaration is at internal/stellar/pricebook.go:71 — read its doc comment first. This repository uses doc comments to record design decisions, and the example should agree with what is there rather than restate it.
- `internal/stellar/pricebook_test.go` already tests this file — add the example there, or in a sibling `example_test.go` in the same package. `go test` only runs `Example*` functions that live alongside the package's other tests.
- The name must be exactly `ExamplePriceBook_VersionAt` — Go attaches an example to a method only via the `ExampleType_Method` form. Naming it `ExampleVersionAt` would silently document the package instead of `PriceBook.VersionAt`.

**Entry point:** `internal/stellar/pricebook.go`

---

## 33. docs(stellar): add a runnable example for SimulateCall

`complexity: low` · 245 points · area `stellar` · `good first issue`

**What's wrong.** `SimulateCall` is exported from `internal/stellar` at internal/stellar/invoke.go:57 (`func SimulateCall(ctx context.Context, client *Client, sourceAccount, contractID, function string, args []xdr.ScVal) (xdr.ScVal, error)`) and has no example. The repository has **zero** `Example` functions across all 239 exported identifiers, so `go doc` shows signatures and prose but never one executable call. It takes a `context.Context` and performs I/O, so a runnable example would need a live Postgres or Soroban endpoint. A compile-only example still documents the call shape and still breaks the build if the signature changes, which is the part worth protecting.

**Proposed fix.** Add `ExampleSimulateCall` for `SimulateCall` (internal/stellar/invoke.go:57), which is compile-checked against the package's existing test stubs rather than a live dependency, with a comment stating why no `// Output:` is asserted.

**Acceptance criteria**

1. `ExampleSimulateCall` exists in `internal/stellar/invoke_test.go` and compiles as part of the package's tests
2. It uses the stubs already defined in the package's tests and opens no real network or database connection
3. It constructs its context explicitly with a timeout, per CLAUDE.md §8
4. It carries a comment explaining why no `// Output:` is asserted, so the omission is deliberate
5. `go test ./internal/stellar/...` passes without Postgres running

**Guidance**

- The declaration is at internal/stellar/invoke.go:57 — read its doc comment first. This repository uses doc comments to record design decisions, and the example should agree with what is there rather than restate it.
- `internal/stellar/invoke_test.go` already tests this file — add the example there, or in a sibling `example_test.go` in the same package. `go test` only runs `Example*` functions that live alongside the package's other tests.
- Reuse the stubs the package's tests already define; the narrow interfaces exist precisely so this works without a live endpoint.

**Entry point:** `internal/stellar/invoke.go`

---

## 34. docs(stellar): add a runnable example for StatementRegistry.ExtendStatementTTL

`complexity: low` · 245 points · area `stellar` · `good first issue`

**What's wrong.** `StatementRegistry.ExtendStatementTTL` is exported from `internal/stellar` at internal/stellar/registry.go:264 (`func (r *StatementRegistry) ExtendStatementTTL(ctx context.Context, signer *keypair.Full, seq uint64, ledgers uint32) (string, error)`) and has no example. The repository has **zero** `Example` functions across all 239 exported identifiers, so `go doc` shows signatures and prose but never one executable call. It takes a `context.Context` and performs I/O, so a runnable example would need a live Postgres or Soroban endpoint. A compile-only example still documents the call shape and still breaks the build if the signature changes, which is the part worth protecting.

**Proposed fix.** Add `ExampleStatementRegistry_ExtendStatementTTL` for `StatementRegistry.ExtendStatementTTL` (internal/stellar/registry.go:264, a method on `StatementRegistry`), which is compile-checked against the package's existing test stubs rather than a live dependency, with a comment stating why no `// Output:` is asserted.

**Acceptance criteria**

1. `ExampleStatementRegistry_ExtendStatementTTL` exists in `internal/stellar/registry_test.go` and compiles as part of the package's tests
2. It uses the stubs already defined in the package's tests and opens no real network or database connection
3. It constructs its context explicitly with a timeout, per CLAUDE.md §8
4. It carries a comment explaining why no `// Output:` is asserted, so the omission is deliberate
5. `go test ./internal/stellar/...` passes without Postgres running

**Guidance**

- The declaration is at internal/stellar/registry.go:264 — read its doc comment first. This repository uses doc comments to record design decisions, and the example should agree with what is there rather than restate it.
- `internal/stellar/registry_test.go` already tests this file — add the example there, or in a sibling `example_test.go` in the same package. `go test` only runs `Example*` functions that live alongside the package's other tests.
- The name must be exactly `ExampleStatementRegistry_ExtendStatementTTL` — Go attaches an example to a method only via the `ExampleType_Method` form. Naming it `ExampleExtendStatementTTL` would silently document the package instead of `StatementRegistry.ExtendStatementTTL`.

**Entry point:** `internal/stellar/registry.go`

---

## 35. docs(stellar): add a runnable example for StatementRegistry.GetDispute

`complexity: low` · 245 points · area `stellar` · `good first issue`

**What's wrong.** `StatementRegistry.GetDispute` is exported from `internal/stellar` at internal/stellar/registry.go:324 (`func (r *StatementRegistry) GetDispute(ctx context.Context, operator string, seq uint64) (*Dispute, error)`) and has no example. The repository has **zero** `Example` functions across all 239 exported identifiers, so `go doc` shows signatures and prose but never one executable call. It takes a `context.Context` and performs I/O, so a runnable example would need a live Postgres or Soroban endpoint. A compile-only example still documents the call shape and still breaks the build if the signature changes, which is the part worth protecting.

**Proposed fix.** Add `ExampleStatementRegistry_GetDispute` for `StatementRegistry.GetDispute` (internal/stellar/registry.go:324, a method on `StatementRegistry`), which is compile-checked against the package's existing test stubs rather than a live dependency, with a comment stating why no `// Output:` is asserted.

**Acceptance criteria**

1. `ExampleStatementRegistry_GetDispute` exists in `internal/stellar/registry_test.go` and compiles as part of the package's tests
2. It uses the stubs already defined in the package's tests and opens no real network or database connection
3. It constructs its context explicitly with a timeout, per CLAUDE.md §8
4. It carries a comment explaining why no `// Output:` is asserted, so the omission is deliberate
5. `go test ./internal/stellar/...` passes without Postgres running

**Guidance**

- The declaration is at internal/stellar/registry.go:324 — read its doc comment first. This repository uses doc comments to record design decisions, and the example should agree with what is there rather than restate it.
- `internal/stellar/registry_test.go` already tests this file — add the example there, or in a sibling `example_test.go` in the same package. `go test` only runs `Example*` functions that live alongside the package's other tests.
- The name must be exactly `ExampleStatementRegistry_GetDispute` — Go attaches an example to a method only via the `ExampleType_Method` form. Naming it `ExampleGetDispute` would silently document the package instead of `StatementRegistry.GetDispute`.

**Entry point:** `internal/stellar/registry.go`

---

## 36. docs(stellar): add a runnable example for StatementRegistry.GetStatement

`complexity: low` · 245 points · area `stellar` · `good first issue`

**What's wrong.** `StatementRegistry.GetStatement` is exported from `internal/stellar` at internal/stellar/registry.go:278 (`func (r *StatementRegistry) GetStatement(ctx context.Context, operator string, seq uint64) (*Statement, error)`) and has no example. The repository has **zero** `Example` functions across all 239 exported identifiers, so `go doc` shows signatures and prose but never one executable call. It takes a `context.Context` and performs I/O, so a runnable example would need a live Postgres or Soroban endpoint. A compile-only example still documents the call shape and still breaks the build if the signature changes, which is the part worth protecting.

**Proposed fix.** Add `ExampleStatementRegistry_GetStatement` for `StatementRegistry.GetStatement` (internal/stellar/registry.go:278, a method on `StatementRegistry`), which is compile-checked against the package's existing test stubs rather than a live dependency, with a comment stating why no `// Output:` is asserted.

**Acceptance criteria**

1. `ExampleStatementRegistry_GetStatement` exists in `internal/stellar/registry_test.go` and compiles as part of the package's tests
2. It uses the stubs already defined in the package's tests and opens no real network or database connection
3. It constructs its context explicitly with a timeout, per CLAUDE.md §8
4. It carries a comment explaining why no `// Output:` is asserted, so the omission is deliberate
5. `go test ./internal/stellar/...` passes without Postgres running

**Guidance**

- The declaration is at internal/stellar/registry.go:278 — read its doc comment first. This repository uses doc comments to record design decisions, and the example should agree with what is there rather than restate it.
- `internal/stellar/registry_test.go` already tests this file — add the example there, or in a sibling `example_test.go` in the same package. `go test` only runs `Example*` functions that live alongside the package's other tests.
- The name must be exactly `ExampleStatementRegistry_GetStatement` — Go attaches an example to a method only via the `ExampleType_Method` form. Naming it `ExampleGetStatement` would silently document the package instead of `StatementRegistry.GetStatement`.

**Entry point:** `internal/stellar/registry.go`

---

## 37. docs(stellar): add a runnable example for StatementRegistry.ListStatements

`complexity: low` · 245 points · area `stellar` · `good first issue`

**What's wrong.** `StatementRegistry.ListStatements` is exported from `internal/stellar` at internal/stellar/registry.go:296 (`func (r *StatementRegistry) ListStatements(ctx context.Context, operator, consumer string) ([]uint64, error)`) and has no example. The repository has **zero** `Example` functions across all 239 exported identifiers, so `go doc` shows signatures and prose but never one executable call. It takes a `context.Context` and performs I/O, so a runnable example would need a live Postgres or Soroban endpoint. A compile-only example still documents the call shape and still breaks the build if the signature changes, which is the part worth protecting.

**Proposed fix.** Add `ExampleStatementRegistry_ListStatements` for `StatementRegistry.ListStatements` (internal/stellar/registry.go:296, a method on `StatementRegistry`), which is compile-checked against the package's existing test stubs rather than a live dependency, with a comment stating why no `// Output:` is asserted.

**Acceptance criteria**

1. `ExampleStatementRegistry_ListStatements` exists in `internal/stellar/registry_test.go` and compiles as part of the package's tests
2. It uses the stubs already defined in the package's tests and opens no real network or database connection
3. It constructs its context explicitly with a timeout, per CLAUDE.md §8
4. It carries a comment explaining why no `// Output:` is asserted, so the omission is deliberate
5. `go test ./internal/stellar/...` passes without Postgres running

**Guidance**

- The declaration is at internal/stellar/registry.go:296 — read its doc comment first. This repository uses doc comments to record design decisions, and the example should agree with what is there rather than restate it.
- `internal/stellar/registry_test.go` already tests this file — add the example there, or in a sibling `example_test.go` in the same package. `go test` only runs `Example*` functions that live alongside the package's other tests.
- The name must be exactly `ExampleStatementRegistry_ListStatements` — Go attaches an example to a method only via the `ExampleType_Method` form. Naming it `ExampleListStatements` would silently document the package instead of `StatementRegistry.ListStatements`.

**Entry point:** `internal/stellar/registry.go`

---

## 38. docs(stellar): add a runnable example for StatementRegistry.OpenDispute

`complexity: low` · 245 points · area `stellar` · `good first issue`

**What's wrong.** `StatementRegistry.OpenDispute` is exported from `internal/stellar` at internal/stellar/registry.go:179 (`func (r *StatementRegistry) OpenDispute(ctx context.Context, signer *keypair.Full, operator string, seq uint64, reasonHash [32]byte) (string, error)`) and has no example. The repository has **zero** `Example` functions across all 239 exported identifiers, so `go doc` shows signatures and prose but never one executable call. It takes a `context.Context` and performs I/O, so a runnable example would need a live Postgres or Soroban endpoint. A compile-only example still documents the call shape and still breaks the build if the signature changes, which is the part worth protecting.

**Proposed fix.** Add `ExampleStatementRegistry_OpenDispute` for `StatementRegistry.OpenDispute` (internal/stellar/registry.go:179, a method on `StatementRegistry`), which is compile-checked against the package's existing test stubs rather than a live dependency, with a comment stating why no `// Output:` is asserted.

**Acceptance criteria**

1. `ExampleStatementRegistry_OpenDispute` exists in `internal/stellar/registry_test.go` and compiles as part of the package's tests
2. It uses the stubs already defined in the package's tests and opens no real network or database connection
3. It constructs its context explicitly with a timeout, per CLAUDE.md §8
4. It carries a comment explaining why no `// Output:` is asserted, so the omission is deliberate
5. `go test ./internal/stellar/...` passes without Postgres running

**Guidance**

- The declaration is at internal/stellar/registry.go:179 — read its doc comment first. This repository uses doc comments to record design decisions, and the example should agree with what is there rather than restate it.
- `internal/stellar/registry_test.go` already tests this file — add the example there, or in a sibling `example_test.go` in the same package. `go test` only runs `Example*` functions that live alongside the package's other tests.
- The name must be exactly `ExampleStatementRegistry_OpenDispute` — Go attaches an example to a method only via the `ExampleType_Method` form. Naming it `ExampleOpenDispute` would silently document the package instead of `StatementRegistry.OpenDispute`.

**Entry point:** `internal/stellar/registry.go`

---

## 39. docs(stellar): add a runnable example for StatementRegistry.VerifyUsage

`complexity: low` · 245 points · area `stellar` · `good first issue`

**What's wrong.** `StatementRegistry.VerifyUsage` is exported from `internal/stellar` at internal/stellar/registry.go:155 (`func (r *StatementRegistry) VerifyUsage(ctx context.Context, operator string, seq uint64, leaf [32]byte, proof [][32]byte) (bool, error)`) and has no example. The repository has **zero** `Example` functions across all 239 exported identifiers, so `go doc` shows signatures and prose but never one executable call. It takes a `context.Context` and performs I/O, so a runnable example would need a live Postgres or Soroban endpoint. A compile-only example still documents the call shape and still breaks the build if the signature changes, which is the part worth protecting.

**Proposed fix.** Add `ExampleStatementRegistry_VerifyUsage` for `StatementRegistry.VerifyUsage` (internal/stellar/registry.go:155, a method on `StatementRegistry`), which is compile-checked against the package's existing test stubs rather than a live dependency, with a comment stating why no `// Output:` is asserted.

**Acceptance criteria**

1. `ExampleStatementRegistry_VerifyUsage` exists in `internal/stellar/registry_test.go` and compiles as part of the package's tests
2. It uses the stubs already defined in the package's tests and opens no real network or database connection
3. It constructs its context explicitly with a timeout, per CLAUDE.md §8
4. It carries a comment explaining why no `// Output:` is asserted, so the omission is deliberate
5. `go test ./internal/stellar/...` passes without Postgres running

**Guidance**

- The declaration is at internal/stellar/registry.go:155 — read its doc comment first. This repository uses doc comments to record design decisions, and the example should agree with what is there rather than restate it.
- `internal/stellar/registry_test.go` already tests this file — add the example there, or in a sibling `example_test.go` in the same package. `go test` only runs `Example*` functions that live alongside the package's other tests.
- The name must be exactly `ExampleStatementRegistry_VerifyUsage` — Go attaches an example to a method only via the `ExampleType_Method` form. Naming it `ExampleVerifyUsage` would silently document the package instead of `StatementRegistry.VerifyUsage`.

**Entry point:** `internal/stellar/registry.go`

---

## 40. docs(store): add a runnable example for Migrate

`complexity: low` · 245 points · area `store` · `good first issue`

**What's wrong.** `Migrate` is exported from `internal/store` at internal/store/migrate.go:107 (`func Migrate(ctx context.Context, pool *pgxpool.Pool, migrations []Migration) (newlyApplied []Migration, resultErr error)`) and has no example. The repository has **zero** `Example` functions across all 239 exported identifiers, so `go doc` shows signatures and prose but never one executable call. It takes a `context.Context` and performs I/O, so a runnable example would need a live Postgres or Soroban endpoint. A compile-only example still documents the call shape and still breaks the build if the signature changes, which is the part worth protecting.

**Proposed fix.** Add `ExampleMigrate` for `Migrate` (internal/store/migrate.go:107), which is compile-checked against the package's existing test stubs rather than a live dependency, with a comment stating why no `// Output:` is asserted.

**Acceptance criteria**

1. `ExampleMigrate` exists in `internal/store/migrate_test.go` and compiles as part of the package's tests
2. It uses the stubs already defined in the package's tests and opens no real network or database connection
3. It constructs its context explicitly with a timeout, per CLAUDE.md §8
4. It carries a comment explaining why no `// Output:` is asserted, so the omission is deliberate
5. `go test ./internal/store/...` passes without Postgres running

**Guidance**

- The declaration is at internal/store/migrate.go:107 — read its doc comment first. This repository uses doc comments to record design decisions, and the example should agree with what is there rather than restate it.
- `internal/store/migrate_test.go` already tests this file — add the example there, or in a sibling `example_test.go` in the same package. `go test` only runs `Example*` functions that live alongside the package's other tests.
- Reuse the stubs the package's tests already define; the narrow interfaces exist precisely so this works without a live endpoint.

**Entry point:** `internal/store/migrate.go`

---

## 41. docs(store): add a runnable example for RequestStore.RecordRequest

`complexity: low` · 245 points · area `store` · `good first issue`

**What's wrong.** `RequestStore.RecordRequest` is exported from `internal/store` at internal/store/requests.go:46 (`func (s *RequestStore) RecordRequest(ctx context.Context, req httpapi.RecordedRequest) error`) and has no example. The repository has **zero** `Example` functions across all 239 exported identifiers, so `go doc` shows signatures and prose but never one executable call. It takes a `context.Context` and performs I/O, so a runnable example would need a live Postgres or Soroban endpoint. A compile-only example still documents the call shape and still breaks the build if the signature changes, which is the part worth protecting.

**Proposed fix.** Add `ExampleRequestStore_RecordRequest` for `RequestStore.RecordRequest` (internal/store/requests.go:46, a method on `RequestStore`), which is compile-checked against the package's existing test stubs rather than a live dependency, with a comment stating why no `// Output:` is asserted.

**Acceptance criteria**

1. `ExampleRequestStore_RecordRequest` exists in `internal/store/requests_test.go` and compiles as part of the package's tests
2. It uses the stubs already defined in the package's tests and opens no real network or database connection
3. It constructs its context explicitly with a timeout, per CLAUDE.md §8
4. It carries a comment explaining why no `// Output:` is asserted, so the omission is deliberate
5. `go test ./internal/store/...` passes without Postgres running

**Guidance**

- The declaration is at internal/store/requests.go:46 — read its doc comment first. This repository uses doc comments to record design decisions, and the example should agree with what is there rather than restate it.
- `internal/store/requests_test.go` already tests this file — add the example there, or in a sibling `example_test.go` in the same package. `go test` only runs `Example*` functions that live alongside the package's other tests.
- The name must be exactly `ExampleRequestStore_RecordRequest` — Go attaches an example to a method only via the `ExampleType_Method` form. Naming it `ExampleRecordRequest` would silently document the package instead of `RequestStore.RecordRequest`.

**Entry point:** `internal/store/requests.go`

---

## 42. test(workspace): make the 38 Example functions that never execute assert their output

`complexity: medium` · 375 points · area `workspace`

**What's wrong.** `go test` only *executes* an example that has an `// Output:` (or `// Unordered output:`) comment; without one it is type-checked and then discarded. A sweep of every `_test.go` in the tree finds **41** examples with no output directive, of which only **3** carry a comment explaining the omission — leaving **38** that silently do nothing. Ten of them are in internal/stellar/channel_test.go, which is exactly why `go tool cover -func` reports 0.0% for the one-way-channel bindings despite examples appearing to exercise them. Wave 2 filed these as documentation work and its own acceptance criteria required either an asserted output or a stated reason; neither is present, so the examples read as verified behaviour while verifying nothing.

**Proposed fix.** 38 Example functions carry no `// Output:` directive and no comment saying why, so `go test` compiles them but never runs them. Give each one an asserted output, or an explicit comment stating why its output cannot be asserted.

**Acceptance criteria**

1. Every Example function in the tree either has an `// Output:`/`// Unordered output:` comment or a comment stating why output is not asserted
2. A test or CI step fails the build if a new Example is added with neither, so this cannot regress
3. `go test ./...` passes with the asserted outputs matching exactly
4. Coverage of internal/stellar/channel.go is reported before and after in the PR description
5. No example is deleted, and no `// Output:` comment is removed to make a test pass

**Guidance**

- internal/store/requests_test.go's ExampleRequestStore shows the accepted form for the 'cannot assert' case — it says which dependency is absent and why. Follow it rather than inventing a new wording.
- The ten examples in internal/stellar/channel_test.go call a live testnet URL. They must not start making real network calls when an output directive makes them run — point them at a recorded response under testdata/stellar/ per CLAUDE.md §8, or document why they stay unasserted.
- Examples needing Postgres should say so explicitly; the repository already skips those tests when Docker is absent, and scripts/test-ci.sh fails CI on a skipped test.
- This overlaps the one-way-channel coverage issue but is not the same work: that one adds tests, this one makes the existing examples actually run.

**Entry point:** `internal/stellar/channel_test.go`

---

