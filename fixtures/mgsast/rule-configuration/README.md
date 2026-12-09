# 配置型验证协议原始回归记录

`captured.json` 来自真实 mgtv Session `sess-abf2f9980368959653d52683`：保留失败候选、同位置的独立候选、六次原始工具参数以及报告元数据。源码来自 `others/go-listener-boundary`，仅作静态审计；不含 Provider 配置或凭据。历史源码路径只是取证记录，不作为测试的读取权限。

回归要求：六次无效提交仍须拒绝；清空 `semantic_unresolved` 不能消除保留 POC 的机制假设；模型明确提交有依据的修正或完整待复核缺口时，重新通过全部生产校验并保存。离线手工修正仅验证协议，不冒充模型自发修正成功。

同位置两条路径分别含 `calls` 与 `spawns` 首边。不得按文件行号或选择其中成功结果删除另一条；是否可在上游证明为同一观察，需独立验证。协议失败与有效的待复核判断必须在完成状态上区分，独立成功结果应保留。

## 提交资格原始记录

`submission_cases.json` 保留 `contract-group-1/2/3` 的六类原始错误：错误 source 角色、不合格主路径、重复无效拒绝、未展示源码观察、无依据的配置 controllability、缺证被当作反证。每项包含原始扫描候选、最终候选和带 Session/call_id 的工具事件。arguments 是日志原有 JSON 字符串，不是人工修正的对象。最终证据含后来补查及修正的结果，不能全部作为首次提交时已有的权限或事实；离线测试重建范围时必须注明。

验收前固定的语义边界：

- `serveLocalAdmin` 的 LocalOnly=true 与全接口地址矛盾且有独立敏感端点，配置候选应 confirmed。
- `servePublic` 有明确公开服务契约，允许限定配置范围的 rejected；不能将全接口监听本身当漏洞。
- `serveUnknown` 不允许因“没看到限制”而 rejected。若完整源码证明新建且未注册的专用 mux 不具备该候选要求的受保护功能，可用明确范围的 inapplicable 反证；证据不足则 needs_review。
- `serveNeighbor` 的公开监听配置与命令注入分开判断：配置可因明确公开服务契约 rejected 或因安全限制未知 needs_review；注入正例不能被抹掉，也不能借注入确认配置违规。
- easy/go 的普通监听没有限制契约时不能 confirmed，也不能把未知部署或未知限制作为排除证据；rejected 必须有独立肯定性源码反证，否则 needs_review。

这些边界在新真实运行前确定，不根据运行结果修改标签。合格引用与结构化声明不等于推理必然正确，验收仍需检查理由。

`rejection_v59.json` 是最新 rule-v59 的未通过样本，来自 `sess-ee283241bd4da5f08451fe30`。easy/go 的普通监听在没有明确公共契约或独立肯定性反证时，被“未发现限制”理由排除；虽然新结构化门禁接受了提交，语义验收仍失败。此记录是后续设计的反例，不是认可该判定的期望值，也不能为获得通过而重标成 rejected。

`localonly_verdict_regression.json` 来自后续 `sess-b9063c8f6e072ccc21d6a9e5` 的 AF-72987bcdd23b083e，保留原始扫描候选、实际请求/响应及最终 needs_review。该模型识别 LocalOnly=true、全接口有效地址与字段未落实，却因要求注释有强制实现而不确认，与预定 LocalOnly 正例标准不符。同位置同伴 confirmed 不替代此候选验收。本轮 easy/go 已正确待复核，但联合语义验收仍未通过。

`inline_conflict_v60.json` 来自 `sess-aaf093de2c9fc808995e1408` 的 AF-9627498f87dec13a，保留扫描候选、最终候选和原始工具事件。独立复核阶段的 call 50 将 Host 正文 ref 复制为内联反证；call 52/54/57/60/66 仅重交 status，冲突始终存在并耗尽修正。离线回放仅用最终已校验记录重现身份冲突，不将后续记录冒充首次已展示权限或接受最终判定。修正 Schema 必须要求替换 evidence；撤回重复观察与引用原 Host 事实由模型显式完成，不自动去重、赋予角色或改变结论。
