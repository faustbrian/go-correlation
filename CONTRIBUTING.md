# Contributing

## Before Editing

1. Read [`AGENTS.md`](AGENTS.md) and the affected package's documentation.
2. Run ordinary Go tests for the affected package before editing.
3. Preserve unrelated work and generated/corpus provenance.

## Changes

Keep commits focused and conventional. Update every affected changelog with
the behavior and migration impact. Public API changes require compatibility
evidence and documentation. Specification behavior requires a decision record,
fixture coverage, and interoperability evidence.

New direct dependencies and dependency updates must follow the
[dependency governance policy](AGENTS.md#dependencies-and-supply-chain). Package-local
update bots are forbidden; the root policy owns every module and action update.

Specification-backed changes must follow the
[specification governance contract](AGENTS.md#design), update
the affected stable decision entries, and complete the Specification Decisions
section of the pull request template. An unresolved interpretation or stale
source pin is release-blocking; peer behavior cannot silently select policy.

Mutation testing is optional and local, not a required PR status.

Do not add machine-specific paths, bypass flags, broad mutation exclusions, or
aggregate quality metrics that hide a failing package.

## Verification

Use Go 1.27.2 for development and CI; both modules retain their Go 1.27.0
minimum. An ordinary checkout is sufficient, without sibling repositories.
Neither module declares services or test tags.

`scripts/check.sh` runs the same checks as CI: `go vet`, `go test -race`, the
glippy lint configured in `.glippy.toml`, govulncheck and gosec. Tool versions
are pinned in `tools/go.mod`, so the Go toolchain is the only prerequisite.
Run one step with `scripts/check.sh test` (or `vet`, `lint`, `vuln`, `gosec`).
`API_BASE=<commit> scripts/check.sh api` fails on incompatible API changes
since that commit; CI runs it against the pull request's base.

The root module's tests run with `-race`; the internal
`integration/siblings` harness runs without it and is excluded from the API
check, as before. Its build runs against the root at the same commit; inside
the harness, `GOWORK=off` instead exercises its published root dependency.
CI also runs `scripts/check-docs.sh` and a 2s fuzz smoke for each fuzz target.
Select the target and package affected by your change for longer local
exploration:

```bash
GOWORK=off go test . -run '^$' -fuzz '^FuzzParseCorrelationID$' -fuzztime=2s
```

glippy accepts the existing findings recorded in each module's `.glippy-baseline.json`; new
findings fail. Fix a finding, or suppress it inline with
`//glippy:ignore <rule> <reason>`. Regenerate the baseline after fixing
findings with:

```bash
GOWORK=off go tool -modfile=tools/go.mod glippy lint --config=.glippy.toml --generate-baseline=.glippy-baseline.json ./...
```

Secret scanning runs gitleaks with `.gitleaks.toml`. Reviewed false positives
go in `.gitleaksignore` as exact finding fingerprints.

Select affected transport and direct consumer tests for public-contract
changes. Report unavailable or failing checks without claiming release
readiness. CI/configuration-only changes do not require a library release.

## Adding A Module

Follow [repository structure policy](AGENTS.md#repository-structure). New modules
require an explicit purpose, ownership boundary, dependency review, full
quality gates, documentation, changelog, license, security policy and
compatibility plan.
