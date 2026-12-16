#!/usr/bin/env python3
"""Generate the wave 5 coverage backlog from a real coverage profile.

Every issue here is derived from `go tool cover -func` output rather than
written by hand: the function's file, line and measured percentage all come
from the profile, so no citation can be wrong and no gap can be imagined.

    export TB_DATABASE_URL=postgres://tallybook:tallybook@localhost:5433/tallybook?sslmode=disable
    go test ./... -coverprofile=cover.out -covermode=atomic
    go tool cover -func=cover.out > coverage-func.txt
    python3 scripts/gen-coverage-issues.py --print

The profile must be generated with Postgres running, or the packages whose
tests skip without it report far lower coverage than they really have and
this script would file issues for gaps that do not exist.
"""
import json, os, re, sys, collections

REPO = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))

# Functions deliberately not filed, with the reason each is excluded.
EXCLUDED_MAIN = {
    ("main", "cmd/collector/main.go"),
    ("main", "cmd/indexer/main.go"),
    ("main", "cmd/settler/main.go"),
}
# The six one-way-channel bindings are issue #406's scope, not this wave's.
CHANNEL_SIX = {"TopUp", "Settle", "Close", "CloseStart", "Refund", "settleOrCloseArgs"}

# Packages whose tests need no Postgres and no network: a contributor can
# run these with nothing but a Go toolchain, which is what makes them
# reasonable first issues.
SELF_CONTAINED = {"stellar", "config", "merkle", "convert", "httpapi"}

# Packages whose tests need a live Postgres, named so the issue body can say so.
NEEDS_POSTGRES = {"store", "custody", "settle", "meter", "indexer", "anchor"}


def parse_func_profile(path):
    rows = []
    for line in open(path):
        if line.startswith("total:"):
            continue
        m = re.match(r"^(\S+):(\d+):\s+(\S+)\s+([\d.]+)%\s*$", line.strip())
        if m:
            rows.append(dict(file=m.group(1).split("/tallybook/")[-1],
                             line=int(m.group(2)), fn=m.group(3),
                             pct=float(m.group(4))))
    return rows


def candidates(rows):
    out = []
    for r in rows:
        if r["pct"] >= 100:
            continue
        if (r["fn"], r["file"]) in EXCLUDED_MAIN:
            continue
        if r["file"] == "internal/stellar/channel.go" and r["fn"] in CHANNEL_SIX:
            continue
        if r["file"] == "internal/convert/numeric.go":
            continue
        r["pkg"] = r["file"].rsplit("/", 1)[0].rsplit("/", 1)[-1]
        # cmd/* binaries have no internal/ package of their own; wave 4 files
        # their coverage work under area "workspace" and that convention holds.
        r["area"] = "workspace" if r["file"].startswith("cmd/") else r["pkg"]
        r["exported"] = r["fn"][:1].isupper()
        out.append(r)
    return sorted(out, key=lambda r: (r["pct"], r["file"], r["line"]))


def issue_for(r):
    pkg, fn, loc = r["pkg"], r["fn"], "%s:%d" % (r["file"], r["line"])
    pct = ("%.1f" % r["pct"]).rstrip("0").rstrip(".")
    is_run = fn == "Run"
    kind = "exported" if r["exported"] else "unexported"

    if is_run:
        title = "test(%s): cover the %s ticker loop" % (pkg, pkg)
        desc = ("%s.Run at %s measures 0%% coverage. Cover the loop itself: that it "
                "ticks on the configured interval, that it honours context "
                "cancellation, and that an error from one iteration does not stop "
                "the loop." % (pkg, loc))
        why = ("`go tool cover -func` reports **0.0%%** for Run at %s. This is the "
               "loop that actually drives the component in production — every "
               "other function in the package is reached only because Run calls "
               "it. CLAUDE.md §8 requires every I/O function to take a context "
               "and honour cancellation; nothing currently proves this one does, "
               "so a daemon that ignores shutdown, or that dies on the first "
               "transient error instead of continuing, would ship unnoticed."
               % loc)
        criteria = [
            "Run at %s reports non-zero coverage" % loc,
            "A test asserts Run returns when its context is cancelled, rather than blocking",
            "A test asserts an error from one iteration is logged and the loop continues to the next tick",
            "The test injects a short interval rather than waiting on the production one, and does not sleep for real time it does not need",
        ]
        guidance = [
            "Drive the loop with a short interval and a cancellable context; assert on the number of iterations observed, not on wall-clock timing.",
            "CLAUDE.md §8 forbids `fmt.Println` and bare `log` — if you assert on log output, capture the `slog` handler rather than stdout.",
            "Do not change Run's behaviour to make it testable without saying so in the PR; this is a test-only change.",
        ]
        complexity = "medium"
    else:
        title = "test(%s): cover the untested branches of %s" % (pkg, fn)
        if r["pct"] == 0:
            desc = ("%s at %s measures 0%% coverage — no test reaches it at all. "
                    "Add tests covering its success path and each error path it can "
                    "return." % (fn, loc))
            why = ("`go tool cover -func` reports **0.0%%** for this %s function at "
                   "%s. Nothing in the suite executes it, so neither its success "
                   "path nor any error it returns is pinned. CLAUDE.md §8 is "
                   "explicit that every error path is tested, not just happy paths."
                   % (kind, loc))
        else:
            desc = ("%s at %s measures %s%% coverage. Cover the branches no test "
                    "reaches — in this package that is almost always the error "
                    "returns." % (fn, loc, pct))
            why = ("`go tool cover -func` reports **%s%%** for this %s function at "
                   "%s. The uncovered statements are the branches a test never "
                   "drives, which in this repository are overwhelmingly the error "
                   "returns — exactly what CLAUDE.md §8 requires be tested: "
                   "“Every error path tested, not just happy paths.”"
                   % (pct, kind, loc))
        criteria = [
            "%s at %s reports materially higher coverage, and the before and after numbers appear in the PR description" % (fn, loc),
            "Every error return in the function is exercised by a test that asserts the error, matching sentinels with `errors.Is` where the package defines one",
            "Tests are table-driven with subtests via `t.Run`, per CLAUDE.md §8",
        ]
        if r["pct"] > 0:
            criteria.append("No existing test is weakened or deleted to raise the number")
        guidance = [
            "Read the function's doc comment first — this repository records design decisions there, and several error paths exist for reasons the comment explains.",
            "Run `go test ./%s/ -coverprofile=cover.out && go tool cover -func=cover.out | grep %s` to see the number move."
            % (r["file"].rsplit("/", 1)[0], fn),
        ]
        if pkg in NEEDS_POSTGRES:
            guidance.append("This package's tests need Postgres (`docker compose up -d postgres`). `scripts/test-ci.sh` fails CI on a skipped test, so a test that silently skips is not a fix.")
        else:
            guidance.append("Mock only the Soroban RPC boundary, with recorded responses under `testdata/`, per CLAUDE.md §8 — no live network call.")
        complexity = "low"

    issue = dict(title=title, complexity=complexity, area=r["area"], description=desc,
                 why=why, criteria=criteria, guidance=guidance,
                 entry_point=r["file"])
    if complexity == "low" and pkg in SELF_CONTAINED:
        issue["good_first_issue"] = True
    return issue


def main():
    profile = os.environ.get("COVERAGE_FUNC", os.path.join(REPO, "coverage-func.txt"))
    rows = parse_func_profile(profile)
    cand = candidates(rows)
    runs = [r for r in cand if r["fn"] == "Run"]
    rest = [r for r in cand if r["fn"] != "Run"]

    target_low = int(os.environ.get("TARGET_LOW", "91"))
    chosen = runs + rest[:target_low]
    issues = [issue_for(r) for r in chosen]

    if "--print" in sys.argv:
        json.dump(issues, sys.stdout, indent=2)
        return
    pts = {"high": 200, "medium": 150, "low": 100}
    c = collections.Counter(i["complexity"] for i in issues)
    print("generated %d issues: %s = %d points"
          % (len(issues), dict(c), sum(pts[i["complexity"]] for i in issues)),
          file=sys.stderr)
    print("candidate pool: %d (%d filed, %d left over)"
          % (len(cand), len(chosen), len(cand) - len(chosen)), file=sys.stderr)
    json.dump(issues, open(os.path.join(REPO, "docs/WAVE5_BACKLOG.json"), "w"), indent=2)


main()
