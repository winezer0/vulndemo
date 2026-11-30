# Implementation notes

## 2026-11-30 Managed process lifecycle fixtures

- others/process-lifecycle/main.go is the reusable executable fixture for Semantic and processkit. It provides interactive LSP, TCP attachment, process trees, launcher-first exit, heartbeat identity and nested owner modes. Tests build the source through explicit paths; processkit CI can override its path with PROCESSKIT_LIFECYCLE_FIXTURE.
- Ignore-shutdown deliberately remains alive after stdin closes, so passing cleanup tests prove forced process termination rather than accidental EOF exit. TCP attachment remains alive across connection closure and is terminated only by its test owner.
- others/lsp-provider/sample.go supplies stable declaration/occurrence coordinates for protocol-to-graph tests. Unit graph data and expected request responses remain in tests; reusable source and process behavior are not duplicated there.
- Windows controlled tests pass with native Job ownership, including abrupt owner death and nested Jobs. Linux and other Unix are subject to the processkit platform contracts; Windows results are not native Unix validation. Fixture source builds locally through the workspace's adjacent processkit dependency; publication is pending.

## 2026-11-30 process lifecycle fixture extension

- Extended others/process-lifecycle/main.go with SCIP output, invalid/empty index, generic waiting and native-picker roles. All reusable new process behavior stays in this fixture.
- Semantic and MGSAST tests reference this source by explicit relative paths. No process-name termination or fixture copy is embedded in a consumer module.

## 2026-11-30 v0.2.1 release fixtures

- Added delayed-shutdown (1.5 seconds) to verify that protocol cleanup has its own deadline after health initialization.
- others/processkit-consumer is an independent module pinned to v0.2.1, without replace. GOWORK=off race tests and vet PASS against the downloaded release; Origin hash matches d7947a495ef4899e9a9022f47a9d7cd42e78c4a4. Windows pipe reads use a bounded owner-stop path because anonymous pipes do not support read deadlines.
- Real Go/C#/Python tests in Semantic use existing easy projects through explicit paths and temporary copies. No duplicated lifecycle executable fixture was added to consumer modules.
