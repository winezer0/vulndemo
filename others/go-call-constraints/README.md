# Go 调用约束回归

从 Enola 的调用形式提炼包身份、字段接收者、返回对象与未知依赖边界；本目录用于 Parser→Resolver→Memory/SQLite 的源码索引回归，不执行示例业务。

- `bytes.NewReader`、`strings.Join`：不能关联到其他包的同名函数。
- `Tracker.stopOnce.Do`：字段声明为 `sync.Once`，不能保留 HTTP Client 候选。
- `StoreQuery`、`CapturedQuery`、`CapturedCrossQuery`：项目内声明、跨包返回对象与闭包捕获关系可用时，应关联实际 `facts.Store.Query`，不能转接到 SQL Query 或项目内同名 Store。
- `QueryNodes`：保留外部 Tree-sitter API 的实际调用形式，但不提供其依赖声明。无 semantic 的索引必须保留未知目标及候选假设，不能宣称已经解析到 tar/sql。
- tar、gzip、SQL、HTTP 正例：修复不得全局禁用这些实际 API。

- `HTTPWrapper`：外部嵌入父类型的声明缺失时，保留合法 `net/http.Client.Do` 候选，不要求将候选升级为已解析。

调用身份、候选证据和边界须在首次索引、增量索引和 SQLite 只读重开后保持。其他合法接口、嵌入和别名能力复用已有相邻 fixture 验证，不在本目录复制。
