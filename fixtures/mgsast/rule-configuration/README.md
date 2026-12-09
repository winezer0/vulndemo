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

## 判定输入受控对照

`verdict_input_controls.json` 保留三个真实 Session 的六份 LocalOnly 首次 `model_request`，以及各候选 `rule_verifier` 阶段在 SQLite 保存的短引用到完整身份映射。Session 分别为 `sess-b9063c8f6e072ccc21d6a9e5`、`sess-aaf093de2c9fc808995e1408`、`sess-ba6be0108d0bcde4d0763e68`。`status` 和 `classification_reason` 是原报告观察值，不是测试认可的期望；六项的预定正例标准仍为 confirmed。

这不是完整物理 HTTP 请求：事件没有同时保存工具 Schema 和 Provider 全部请求选项，不能声称两轮物理请求完全相同。原始 messages 不改写；映射只在离线测试中通过生产结构化身份 visitor 还原，不替换源码、说明或自由文本中的字符串，也不赋予历史路径读取权限。

离线回归验证六份输入的投影可逆、同作用域重投影稳定、证据记录倒序后事实无损及源码不变，并列出同路径家族跨 Session 的全部 JSON 差异。不同 calls/spawns 家族持续独立，不抹除路径、合并候选或根据成功同伴修改失败记录。此测试不调用模型，不能据此证明模型对顺序或别名不敏感。

## 完整物理请求与有界真实对照

`verdict_wire_controls.json` 从同一 v61 Session 的完整 `http_request_completed` 另行导出两个首次请求，原 HTTP 响应均为200。保存原始 body、SHA-256、exchange_id 和阶段引用表，不保存认证请求头。此前 model_request fixture 没有 Schema，不表示数据库中不存在完整 HTTP 事件。

生产 Project 生成 scope=101 的新短引用，另一路仅倒序 evidence.records。源码、系统/任务/引用说明、工具 Schema 及每个候选的全部非消息请求参数保持不变；还原后完整事实相同。不同候选继续保留各自的 calls/spawns、身份及参数，不跨候选掩盖差异。

`verdict_wire_results.json` 保存实验 `verdict-wire-20261209T060339Z` 的14次原始响应、SHA-256、各臂引用映射及用量收据。原输入5次、别名4次、记录倒序5次均提交 confirmed，原生 JSON Schema 均合法。实际消耗216288 Token（输入200724、输出15564）；300000授权剩余83712，小于下一请求的保守预留87048，故原计划18次仅完成14次，不把未执行4次算通过。

这是固定首次物理请求的独立实验，没有新建审计 Session、执行证据工具、修正或独立复核，也没有运行 Host 全部证据门禁。Schema 合法不等于引用角色合格或已发布有效判定；14次同标签不能证明模型普遍稳定或排除顺序/别名的概率性影响。不自动补额、不重发失败请求；未知用量须保留预留并停止。

## 首次 Host 门禁离线回放

`verdict_first_candidates.json` 保存同一 v61 Session 扫描阶段 verification source set 中的两条原始候选、集合摘要及三个冻结源文件；没有借用最终判定中的后续证据。`verdict_first_contexts.json` 是生产 Rule Profile.BuildContext 在原只读 CodeIndex 上重建的完整 Host 上下文，用于保留原始角色、快照和权限校验依据。其模型投影与首次捕获的完整物理请求逐字段一致；可选 `TestRebuildVerdictFirstContexts` 再核对原始图，常规测试不依赖该本地数据库。完整上下文比模型精简视图大，不作为生产日志投影或模型输入。

`verdict_host_replay.json` 由 modelidentity 的生产 responseRestorer 从14份原始响应及各臂引用表生成，保存响应摘要；仅保存两份公共输入，避免逐次复制上下文。测试重新生成并对照派生结果，不能手改派生参数使错误样本通过。原始响应文件不变。

修复前首次 Host 接受10/14；复用源码投影片段计算、补齐实际展示片段的权限登记后为11/14。剩余三份缺确认分类，其中一份还将 Host 正文 ref 复制为内联观察，必须继续拒绝。回归另用明确标注的人工补丁验证修正字段和合法恢复，不把这些补丁当成原始模型输出。14份语义标签正确、14份结构合法、11份首次 Host 接受是三个独立口径，不能混为14次完整真实验收通过。
