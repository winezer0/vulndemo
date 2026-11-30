# Implementation notes

## 2026-11-30 Managed process lifecycle fixtures

- others/process-lifecycle/main.go is the reusable executable fixture for Semantic and processkit. It provides interactive LSP, TCP attachment, process trees, launcher-first exit, heartbeat identity and nested owner modes. Tests build the source through explicit paths; processkit CI can override its path with PROCESSKIT_LIFECYCLE_FIXTURE.
- Ignore-shutdown deliberately remains alive after stdin closes, so passing cleanup tests prove forced process termination rather than accidental EOF exit. TCP attachment remains alive across connection closure and is terminated only by its test owner.
- others/lsp-provider/sample.go supplies stable declaration/occurrence coordinates for protocol-to-graph tests. Unit graph data and expected request responses remain in tests; reusable source and process behavior are not duplicated there.
- Windows controlled tests pass with native Job ownership, including abrupt owner death and nested Jobs. Linux and other Unix are subject to the processkit platform contracts; Windows results are not native Unix validation. Fixture source builds locally through the workspace's adjacent processkit dependency; publication is pending.

## 2026-11-30 process lifecycle fixture extension

- Extended others/process-lifecycle/main.go with SCIP output, invalid/empty index, generic waiting and native-picker roles. All reusable new process behavior stays in this fixture.
- Semantic and MGSAST tests reference this source by explicit relative paths. No process-name termination or fixture copy is embedded in a consumer module.
