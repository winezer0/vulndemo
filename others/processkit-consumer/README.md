# processkit 独立消费验证

本模块只依赖发布版本 v0.2.3，不使用 workspace 或本地 replace。共享进程 fixture 位于相邻的 `../process-lifecycle/main.go`。

在固定 GOCACHE/GOMODCACHE 环境下运行：

```powershell
$env:GOWORK = 'off'
go mod download
go test -mod=readonly -race -count=1 -timeout=2m .
go vet -mod=readonly .
```

覆盖 Run 完整输出、Start 资源策略和退出确认、StartStdio 双向协议及管道释放。Windows 额外检查 Job 资源限制。测试启动构建工具只用于生成共享 fixture；所有被验证的业务进程均由 processkit Handle 管理。

v0.2.0 曾被重复指向不同源码，已有下载缓存可能保留旧内容。不得要求消费者清空缓存或关闭校验来替代新版本；当前 fixture 固定验证 v0.2.3。
