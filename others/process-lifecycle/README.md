# 受管进程生命周期 fixture

`main.go` 是 Semantic 与 processkit 共用的可执行回归样例，模块测试通过明确源码路径构建，不复制 fixture。构建需要包含相邻 processkit 的 Go workspace；独立使用时应配置相应模块依赖。

支持 `lsp`、`lsp-launcher`、`tcp-lsp`、`echo`、`output`、`failed`、`owner`、`launcher`、`launcher-exit`、`heartbeat` 模式。`-directory` 保存角色 PID 和 heartbeat；TCP 模式另写入监听地址。`-behavior` 可选择正常、初始化失败、忽略初始化或忽略关闭。忽略关闭模式在 stdin EOF 后仍保持存活，以验证强制回收。

`PROCESS_LIFECYCLE_MODE` 和 `PROCESS_LIFECYCLE_DIRECTORY` 提供无参数启动默认值。测试仅操作自身创建的进程句柄和 PID，不按进程名清理。`owner` 再建立受管树，用于父进程异常退出及 Windows 嵌套 Job 回归。

Windows 使用 Job 创建属性；Linux 遵守 processkit guardian/进程组约定；macOS 和其他 Unix 不保证宿主异常退出时自动回收。跨平台编译通过不等于原生运行验证。
