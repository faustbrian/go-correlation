# Verification

[Documentation index](README.md) · [Repository entry](../README.md)

`scripts/check.sh` runs the same checks as CI: `go vet`, root tests under the
race detector, including default factory uniqueness and context identity,
glippy, govulncheck and gosec. This alone does not prove release readiness.
Mutation tests invert trust,
fresh request generation, immediate causation, duplicate precedence, overwrite,
proxy trust, transport bounds, custom JSON-RPC field validation, deterministic
versioning, typed-nil generator rejection, root-creation ordering and failure
atomicity, legacy-method delegation, and redaction decisions; mutation testing
is optional and local.

The race detector covers factory, context, and transport tests. Fuzz smoke
tests exercise typed parsing, carrier extraction, HTTP headers, and raw JSON-RPC
metadata. Allocation benchmarks report hop generation, carrier round trips, and
bounded oversized-value rejection. API and documentation checks are
deterministic checked-in gates. Ordinary hosted CI exercises its selected
module contract; it is not evidence that the separate release rehearsal has
passed.

The sibling integration module compiles and executes the request ID bridge,
`log` attributes, and `telemetry` links against the published versions in its
module manifest when workspace discovery is disabled. That does not inject the
candidate root source or prove current fleet composition. `scripts/check.sh`,
like the intentional parent workspace, selects the local correlation root;
the other sibling libraries remain published dependencies.

Choose the next guide in the [documentation index](README.md)
or return to the [repository entry](../README.md) for installation and ownership.
