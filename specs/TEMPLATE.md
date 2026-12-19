# NNN — Title

- Status: `draft`
- Depends on: `000`

## Goal

One sentence: the observable capability that exists when this spec is done (what a human can run or see).

## Invariants

From [000-constitution.md](000-constitution.md): state the constitutional rules this spec relies on or enforces. Add only the constraints specific to this spec (Go packages, exported types, interfaces, byte bounds, XML schema, numerical limits, error handling).

## Behavior

The rules a caller can observe: public Go packages, function signatures, interfaces, structs, exact output strings, return values, errors, and side effects. Numbers, formulas, and semantics live in this file. This text does not point at another implementation.

### Component or algorithm

Describe one observable unit per subsection. Use code blocks for exact Go signatures, XML, byte layouts, or formulas.

## Acceptance

The `go test` files, table-driven test names, CLI commands, and human checkpoints that lock every rule above. Name test files and functions (for example `mmpzify/internal/mod/header_test.go::TestHeaderOffsets`). When this spec exposes a usable surface, include at least one human-runnable checkpoint; if the checkpoint is only a named test, say so explicitly.

## Out of scope

What stays in a later spec. Name the spec id.

## Tasks

Check a box only in the change that implements that task. One change implements one task and stops. Set this spec to `done` in [INDEX.md](INDEX.md) only when every box is checked. Prefer one git commit per task. Keep each task atomic — do not join independent deliverables with "and".

- [ ] NNN.1 Short name — what becomes true, and which test or command locks it.
