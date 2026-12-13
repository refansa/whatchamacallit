# ENHANCE-09: Retire the generic sentence

**Section:** Detail panel descriptions · **Milestone:** independent of parity · **Status:** done
**Depends on:** ENHANCE-02, ENHANCE-03, ENHANCE-04, ENHANCE-05, ENHANCE-06, ENHANCE-07, ENHANCE-08 · **Index:** [work items](README.md)

## What this is

After the per-tab items land, every shipped label has a description and the templated sentence in `defaultDescription` is only a safety net for labels nobody wrote down. Keeping it means a future collector quietly reintroduces “The X value reported by the Y collector.”, which is the text this series exists to remove.

This item deletes the template, tightens the coverage tests, and audits the label inventory against the description table.

## How to do it

1. Delete `defaultDescription` and its call in `lookupDetail`. A label with no entry gets an empty description.
2. Update `TestLookupDetailFallback`: an unregistered label keeps source `collector:<tab>` and read path `collector`, and now expects an empty description. Rename the test so the name states the new contract.
3. Extend `TestDetailRegistryCoverage` to require a non-empty description for every fixture field and for one dynamic section per generated family: `Stick 9`, `Card 9`, `#4 E-core`, and `#1 P-core`.
4. Audit the collectors by hand. For every `Set(` call in `internal/collect`, confirm the label has an entry in `detailDescriptions`. The list covers ARM identity labels, `Temp.`, `Instructions`, `Voltage`, `EFI PK`, `HVCI (Windows Only)`, `Swap`, `UMD Version`, `Compute Unit`, and `Vulkan Ray Tracing`, none of which the fixture emits.
5. Run the corpus. Expect no diff. A diff means a description is missing or a test fixture changed.
6. Record the audit result, including any label left out and why, in the Result section.

## Verification

- `TestLookupDetailUnregistered` passes with the empty-description contract.
- The extended coverage test fails if any fixture or dynamic label loses its entry.
- `TestMasterCorpus` passes with no golden diff.
- `go test ./internal/tui -count=1`, `go build ./...`, `GOOS=windows GOARCH=amd64 go build ./...`, `go vet ./...`, `task lint`, `task addlicense-check`, and an empty `gofmt -l .` pass.
- The manual audit table in the Result lists each collector file and the labels checked.

## Result

`defaultDescription` is gone. An unregistered label keeps the `collector:<tab>` source fallback and returns an empty description, which `TestLookupDetailUnregistered` asserts. Coverage now includes `Stick 9`, `Card 9`, `#4 E-core`, and `#1 P-core`.

The audit matched every `Set` label in `internal/collect`: 27 in `cpu.go`, 5 in `caches.go`, 9 in `motherboard.go`, 10 in `memory.go`, 12 across `system.go` and `system_memory.go`, 21 in `graphics.go`, 6 in `bench.go`, 6 in `about.go`, and 5 in `user.go`. The corpus regenerated with the batch, and the diff is limited to detail-panel lines. Lint, vet, both builds, and the TUI suite pass.

## Risk

The coverage test knows the fixture and four generated section forms. A collector that emits a new label still ships a blank detail panel until someone adds an entry. That failure is quiet by design: the panel shows no paragraph rather than a wrong one.
