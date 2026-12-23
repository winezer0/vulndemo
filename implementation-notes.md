# Implementation notes

## 2026-12-23 Recursive flow query fixture

- Added `others/recursive-flow`: terminating direct recursion, mutual recursion with two real sink exits, an ordinary call control, and a disconnected target. Each callable has a stable value parameter for true taint endpoint selection. Sink only consumes a value; no external command or network access is performed.
- CodeIndex acceptance indexes this source into Memory and SQLite and reopens SQLite before querying. MGSAST acceptance uses the production persisted Session and evidence adapter. Source is shared rather than duplicated in consumer test modules. See those modules' implementation notes for exact path counts, benchmarks and evidence boundaries.

## 2026-12-01 JavaScript LSP project context

- easy/js/jsconfig.json declares the existing CommonJS fixture as one JavaScript project for cross-file LSP checks. It includes source JavaScript and excludes node_modules without adding runtime dependencies.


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

## 2026-11-30 processkit v0.2.2 switch

- The standalone consumer now requires the published v0.2.2 with GOWORK=off and no replace. Downloaded Origin afd24f9cde7765a91c2994701bf5bd0a35ab4ed0 matches the remote tag and includes the Darwin group-exit repair.
- go test -mod=readonly -race -count=1 -timeout=240s . and go vet -mod=readonly . PASS against the published module. Updated the consumer README and regenerated checksums using the fixed shared caches.

## 2026-12-04 SCIP 子进程集成夹具

- `others/process-lifecycle` 增加 `scip-input` 测试模式：从测试提供的 JSON 文件读取 SCIP 内容，再写入命令行传入的 `--output` 路径。该模式复用原有可编译子进程夹具，不依赖安装真实 SCIP 工具。
- CodeIndex 的端到端回归通过此模式验证 SCIP 富化在 Memory 与 SQLite 的位置投影和失败行为；Semantic `go test ./scip -count=1` 通过，原有 lifecycle 模式保持可用。
