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

## 敏感来源与可控性门禁

`sensitive_origin_f25.json` 保存 `sess-ff22b6b30c4a21fff6b7d50d` 的原始敏感读取候选 `AF-0cb928f77e27d76c`，来源为扫描冻结 verification_sources，以及调用13、21、29、37、45的原始与按当时引用表还原的参数。原始操作是 call/Getenv，源码位于 `others/go-listener-boundary/main.go`；响应输出是影响证据，不替换原始匹配操作。没有复制配置或认证头。

首份调用同时缺少合格 source、没有分类复现前提，并触及原 source-dependent=controlled 的错误前提。回归保留原始拒绝，并明确用测试补丁增加已展示来源、输出观察及条件角色；不能将补丁后的成功当作历史模型自行恢复。三份状态修改仍因缺少新理由而拒绝，最后的 needs_review 保留原貌。该 fixture 用于原生提交、有限修正、保存重开及报告一致性验证，不承诺模型语义稳定。

## 公开监听器判定差异的离线核查

`public_listener_v62.json` 保存 `sess-745def68aa1e51697506fbfc` 的两个公开监听器首次完整物理请求、原始字节 SHA-256、各自阶段的持久短引用表以及观察到的判定理由。仅从 `http_request_completed` 提取 body；不保存 URL、认证头或 Provider 配置。两个历史标签分别为 rejected / needs_review，属于观察值，不是认可两种结论都正确。

两份请求的五个完整函数、其余实际展示的源码窗口、source_coverage、系统说明和工具 Schema 一致。实际路径分别为 `main -> calls -> servePublic -> calls -> ListenAndServe` 与 `main -> spawns -> servePublic -> calls -> ListenAndServe`；两者的末端监听出现位置相同，但关系种类、首边元数据、FlowIdentity、证据目录和补充上下文不同，不能把整个输入声称为等价或按同一行号合并。置信度分别为1.0/0.9，最大输出分别为10975/11069；尚未证明这些差异与语义分歧的因果关系。

两项均首次终态提交成功，没有修正；原始理由直接存在公开意图是否需要额外权威契约的分歧，不是协议耗尽或报告投影丢失。`TestPublicListenerWireControls` 复用生产身份逆变换与投影，分别为每个候选构建原输入、别名、记录倒序三臂，核对每臂的完整事实和原有消息/工具契约。该离线测试不调用模型、不执行 Host 全部判定门禁，不能证明模型对表示变化稳定或宣称语义验收完成。

## 公开监听器12次首次响应对照

`public_wire_results_v62.json` 保存两个v62公开监听器候选在原输入、生产短引用别名、记录倒序三臂各两次的12份原始HTTP响应、SHA-256、同臂请求摘要、引用表及子收据。累计185121 Token，关联原100万授权累计599244，剩400756、预留0。不保存认证头、地址或Provider配置，不修改原模型参数或响应。

12份首次输出均为rejected且原生JSON Schema合法；生产拒绝声明检查仅7份通过。第4、5、11、12份缺少配置拒绝对象，第9份拒绝类型与控制声明矛盾。第6份文字理由否认存在肯定性反证却仍拒绝，结构合法不能替代语义判断。回归保留这些错误，不补写模型理由或反证。

原始请求字段描述要求配置rejected有rejection，但工具总说明仍说无需重复拒绝字段，记录为确定的投影说明冲突；尚不能据此解释全部历史状态波动。本实验不执行Host工具、完整权限、保存或报告链，也不证明模型普遍稳定，不计完整Scan+Verify通过。两个calls/spawns路径独立保留。

## 公开监听器完整Host链路离线回放

`public_first_candidates_v62.json` 从原v62 Session的扫描冻结verification_sources导出两条Candidate，保留来源集合摘要、源码身份及三个原始文件，不使用最终报告回填证据。`public_first_contexts_v62.json` 由生产Rule Profile.BuildContext在原只读CodeIndex上重建；可选TestRebuildPublicListenerFirstContexts通过原图再次核对，普通离线回归不需要本地Session数据库。

`public_host_replay_v62.json` 通过生产modelidentity逆投影由12份原始响应及各臂引用表生成，保留原响应摘要。TestPublicListenerHostReplayExport重新生成并逐字段比较；禁止手改派生参数让原始错误通过。首次Submitter的模型输入与原物理请求还原后逐字段一致。

完整Host首次接受7/12，其他5份继续拒绝；测试另用明确标注的人工评估对象验证合法修正，不算模型真实恢复。12条合法路径覆盖StageStore保存关闭重开、Service恢复及最终门禁、Journal重开与RuleScan报告。模型评估在报告中保持model_proposed，未被提升为Host已证明的反证。第6份文字推理的矛盾仍保留，离线接受不表示其语义通过，也不表示说明修复后模型已实时复测。

## 公开监听器真实提交闭环

`public_live_loop_v62.json` 保存说明修复后`public-loop-v62-2`的两条实际响应及SHA-256、SQLite短引用逆表、Host实际执行的canonical参数和报告中的理由。源码及首次Host上下文复用上面的原始v62材料，不复制认证头、URL或配置。两条均首次rejected，无人工补丁或修正；30213 Token、测试24.30秒。此前文件型Store的canonical预检36748 Token仍列入同一200000/8次子限额，总计4次66961，父授权剩333795、预留0。

`TestPublicListenerLiveInverse`经生产逆变换核对物理响应和实际参数；`TestPublicListenerLiveReceiptReplay`使用原首次上下文重跑Submitter、恢复、Journal及报告门禁，保持理由及完整收据。两次响应依赖公开用途及固定公共响应的肯定性源码，不借用相邻缺陷；每条仅一次复测，不能保证模型普遍稳定，也不代替完整RuleScan+Verify或easy/go。实时没有触发修正或撤回，不把历史离线修正回归计为本轮真实恢复。

## 完整联合复测仍存在的拒绝依据错误

`joint_v62_qualification.json` 来自ca69d5ac上的真实完整Session sess-4a06a937fd40e881cf8d0343，保留原始扫描Candidate、首次提交/错误/修正、被接受的最终报告Candidate及来源集合摘要。只选取两个代表性失败：空mux监听器AF-e880c58e92c6007c与邻近监听器AF-830f298bb297b151；没有复制认证头、地址或Provider配置。

两者原始rejected是观察值，不是认可标签。Host在补齐rejection后接受结构和引用，但其中仍把“未建立访问限制”当成必要条件反证。空mux的完整注册范围、邻近监听器的肯定性公开用途和独立注入应分别分析；不能把同一标签或有效源码引用当作推理正确，也不能直接改成needs_review凑验收。此次完整组16/16有效、失败0，但语义联合验收未通过，easy/go未启动；479283 Token记入新100万授权，剩520717、预留0。

## 配置分类目录精简的真实对照

`joint_first_candidates_v62.json`只导出同一Session冻结verification source set中的两条原始候选及三个原始文件；`joint_first_contexts_v62.json`由生产Rule BuildContext在该Session只读CodeIndex重建。`joint_first_model_inputs_v62.json`保留同次首次canonical模型消息。TestJointFirstInputMatchesCapture逐字段对照两者，仅允许显式模型视图v9→v10配置目录版本；后续补证、最终报告或同伴结果不扩大首次权限。TestRebuildJointFirstContexts可选重新核对原只读图，普通回归无需本地Session。

`configuration_catalog_live_v10.json`保存目录对照5份原始HTTP响应及SHA-256、各臂SQLite引用逆表、实际canonical提交/修正、4项观察状态与理由。生产逆投影检验全部5份响应；Host回放沿实际review_gaps修正、保存重开、Journal与报告检查，无人工补写。没有保存认证头、URL或Provider配置。观察状态只为忠实回放，不是认可语义标签。

两条unknown臂均needs_review；neighbor原目录rejected，精简目录needs_review且需1次review_gaps修正。4/4执行接受不代表语义一致。源码/事实/权限和每候选工具一致，但运行时按上下文动态推导的max_tokens相差504，故不声称严格目录单变量因果或耗时收益。共73758 Token/5请求/53.99秒，父账剩446959、预留0，旧333795不动；未继续完整组或easy/go，未自动补额。

## 完整显示窗口引用与采样对照

`source_context_live_v11.json`保留2026-12-09后续8份原始响应、摘要、实际参数、SQLite逆表及观察结果。配置v11只把已实际完整显示的Host冻结窗口加入上下文引用目录，包含函数外的用途注释；不把注释提升为Host语义证明。当前历史输入核对展开无损分组后仅允许这些明确新增的窗口条目和引用选项，原始源码、事实及原引用元数据仍逐字段对比。

第一阶段4次60029 Token，固定max_tokens=8192，两个候选各两次且分别独立存储。同一候选两次物理请求字节完全相同，unknown仍rejected/needs_review不同；neighbor两次needs_review。第二阶段测试组合显式temperature=0，继承前4次请求和用量，共用原200000/8次限额；又4次60342 Token，仅完成3/4单元，最后一项被本地请求上限阻断，没有上游调用。unknown仍不同，不能认定温度0修复语义；不能用未执行的neighbor第二次凑成功。

第二阶段unknown第二次首次响应因review_gaps[0].limitation引用当前轮合法短引用而在工具前被拒绝，随后有一次真实修正。`observed_tool_executed=false`保留这一历史事实；派生canonical_arguments仅作当前逆变换期望，不伪称当时已执行。`TestVisibleSourceContextLiveInverse`使用生产逆变换核对全部8份原文；`TestVisibleSourceContextRecordedAcceptance`在原首次上下文中回放7个实际有响应的单元，证明限定的分析文本引用修复可令原来被挡住的首次响应直接进入Host并保存恢复，不需人工改写决定。原来6项已接受首次结果的状态和理由保持一致；观察标签不作为语义正确的金标准。

两阶段合计120371 Token、8次，父账累计673412、剩326588，预留0，旧333795不动。完整组及easy/go均未开始，没有认证头、URL或配置进入本fixture。
