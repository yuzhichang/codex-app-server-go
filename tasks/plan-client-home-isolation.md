# 计划书：在单个 codex app-server 进程内按 SDK clientId 隔离 CODEX_HOME 与 memory

| 项目 | 值 |
|---|---|
| 日期 | 2026-12-25 |
| 目标仓库 1 | `https://github.com/yuzhichang/codex`（fork，承载 app-server / protocol 改造） |
| 目标仓库 2 | `github.com/yuzhichang/codex-app-server-go`（Go SDK 与 submodule pin） |
| 当前协议锚点 | `codex` submodule @ `rust-v0.180.0`（`cc8ab2ea5`） |
| Fork 现状 | fork 已存在；`main` 当前为较新的上游同步提交（`7eed30a`），另有 `fix/plaintext-collaboration-*` 分支 |
| 状态 | 草案，待评审 |
| 方案性质 | **单进程多客户端**：修改 fork 的 app-server/protocol，再同步到 Go SDK；不再采用“每 clientId 一个进程” |

## 1. 结论（TL;DR）

采用 **一个共享的 `codex app-server` 进程 + 进程内按 SDK clientId 路由的 `ClientRuntime`** 方案：

1. fork 在 `initialize` 握手增加可选的 `clientId`（SDK 通过 `WithClientID` 发送），并在 `InitializeResponse` 中返回客户端隔离标志和该客户端的 `codexHome`（由请求连接确定）。
2. app-server 启动时以 `--client-home-root <DIR>` 开启多客户端模式；每个 clientId 对应 `<client-home-root>/<clientId>` 这个独立 `CODEX_HOME`。第一个携带该 ID 的 `initialize` 触发 home 创建与可选的 seed，并惰性创建 `ClientRuntime`；同 clientId 的多个连接共享同一 runtime。
3. `ClientRuntime` 持有该客户端独立的 `ConfigManager`、`AuthManager`、`StateRuntime`/`StateDbHandle`、`ThreadManager`/`ThreadStore`、`EnvironmentManager`、插件/技能、memory 相关处理器等；memory 文件与全部 SQLite 都落在客户端 home 内。连接路由、Outgoing 路由和线程/通知/审批都按客户端过滤，绝不允许跨客户端访问 thread 或 event。
4. memory 通过共享 app-server 启动参数统一开启（`-c features.memories=true`、`memories.generate_memories=true`、`memories.use_memories=true`，可选 `memories.version`）。**`memories.extract_model` 与 `memories.consolidation_model` 是 per-client 配置**，分别从各自 client home 的 `config.toml`（或经该客户端 `config/value/write`、`config/batchWrite`）读取，服务端不得用全局 `-c` 覆盖；任一字段为空（含只由空白组成）时，使用该 client 创建首次 session 时传入的 chat model（`thread/start` 的 `model`，未传时为该请求解析出的有效 chat model）作为回退，并记录在该 client 的 metadata 中。本机示例可以在 per-client config 设置两个字段为 `group/zc-flash`，或留空让首次 session 的 chat model 生效。
5. 提供 **per-client 设置 API**：服务端复用并客户端化现有 `config/read`、`config/value/write`、`config/batchWrite`（写入当前连接 clientId 的 `<client-home>/config.toml`），并在 `ConfigReadResponse` 增加只读的 `memories` 视图（configured/effective/source/first-session chat model）；SDK 新增类型化便捷 API `Client.MemoryModelSettings` 与 `Client.SetMemoryModelSettings`（原子 patch、空值清除回退、乐观锁），详见 §4.5。
6. SDK 只增加 clientId 传递与校验（`WithClientID`），不再通过 `WithProcessEnv` 为每个 clientId 启动独立进程或设置 `CODEX_HOME`。待 fork commit 就绪后，SDK 将 submodule 指向 fork 提交、执行 `make sync` 重新生成 schema/types，并回归 conformance。
7. **安全前提**：共享进程中 `initialize` 由客户端声称的 `clientId` 不能直接作为网络信任边界；远程/WS 连接必须通过连接认证（transport `ConnectionAuth` 或等价网关）绑定 clientId，见 §5。CODEX_HOME 隔离仍不是 OS/工作区沙箱。

> 如果用未修改的上游 `codex`（当前 pin 的 `cc8ab2ea5`），上述能力不存在；`clientId` 会被忽略，所有连接仍会落到进程级共享 home。因此本计划必须与 fork 修改一起交付，并让 SDK 在服务端未声明 `clientIsolation` 时 fail-fast，避免静默回落到共享 home。

## 2. 背景：为什么必须改 fork

以下均为当前 pinned `codex` 源码实测事实（fork 改造的切入点）：

| 事实 | 证据 |
|---|---|
| `codex app-server` 启动时只解析一次进程级 `CODEX_HOME`，且该目录必须已存在 | `codex/codex-rs/app-server/src/lib.rs:557`；`codex/codex-rs/utils/home-dir/src/lib.rs:13-50` |
| `ConfigManager` 构造时固定一个 `codex_home`，之后每个线程加载配置都复用它 | `codex/codex-rs/app-server/src/config_manager.rs:57-68`、`817-827` |
| `MessageProcessor` 只创建一次 `thread_store`、`state_db`、`ThreadManager`、`EnvironmentManager` 等进程级对象 | `codex/codex-rs/app-server/src/lib.rs:676-685`；`codex/codex-rs/app-server/src/message_processor.rs:344-470` |
| `StateRuntime::init` 按传入的 `SqliteConfig` 打开 state/logs/goals/memories/queue 等数据库；memory 查询都挂在同一个 `state_db` 上 | `codex/codex-rs/state/src/runtime.rs:119-290`；`codex/codex-rs/state/src/runtime/memory_versions.rs:10-45` |
| memory 根目录由 `codex_home + version.directory_name()` 决定（V1=`memories`，V2=`memories_v2`） | `codex/codex-rs/protocol/src/memory_version.rs:9-26`；`codex/codex-rs/core/src/config/mod.rs:3950` |
| SQLite 文件 `memories_1.sqlite` / `memories_v2_1.sqlite` 位于 `sqlite_home`；`sqlite_home` 默认等于 `codex_home`，但可被配置或进程环境 `CODEX_SQLITE_HOME` 指向别处 | `codex/codex-rs/state/src/sqlite.rs:50-54`、`119-135`；`codex/codex-rs/core/src/config/mod.rs:301-311`、`4640-4648` |
| `thread/memory/read`、`memory/status`、`memory/reset` 使用线程/进程的 `config.codex_home` 与 `state_db` | `codex/codex-rs/app-server/src/request_processors/thread_memory.rs:8-28`；`memory_status.rs:9-57`；`thread_processor.rs:2104-2123` |
| memory 启动任务由 turn 处理器异步触发，使用该线程的 `ThreadManager`、`config`、权限与 `ProviderAuthContext` | `codex/codex-rs/app-server/src/request_processors/turn_processor.rs:852-865`；`codex/codex-rs/memories/write/src/start.rs:24-62` |
| memory 只在非 ephemeral、非子 agent、feature 开启且 state DB 可用时运行；默认 `memories` feature 关闭 | `codex/codex-rs/memories/write/src/start.rs:32-37`；`codex/codex-rs/features/src/lib.rs:1640-1643` |
| 新启用 memory 且没有 `memories/` 目录时自动选 V2 | `codex/codex-rs/core/src/config/mod.rs:3939-3952` |
| memory 默认模型为 `gpt-6-luna` / `gpt-6.1-terra`；可用 `extract_model` / `consolidation_model` 覆盖 | `codex/codex-rs/model-provider/src/provider.rs:107-111`；`memories/write/src/phase1.rs:161-166`；`phase2.rs:364-370` |
| `thread/memory/read` 读取 `memory_summary.md`；summary 缺失/空白时不注入 memory 指令 | `codex/codex-rs/app-server/src/request_processors/thread_memory.rs:14-24`；`ext/memories/src/prompts.rs:30-63` |
| `InitializeParams` 目前只有 `clientInfo` 与 `capabilities`；`InitializeResponse` 已返回 `codex_home`，可作为多客户端 home 的可见性验证 | `codex/codex-rs/app-server-protocol/src/protocol/v1.rs:27-33`、`76-88` |

结论：上游没有“按连接切换 codex_home”的字段或路由；现有三个进程级单例（`ConfigManager`、`StateRuntime`/`StateDbHandle`、`ThreadManager`/`EnvironmentManager`/`AuthManager`）必须由 fork 按 clientId 拆分。这正由 `yuzhichang/codex` fork 承担。

## 3. 方案选择

### 3.1 采用：单进程内按 clientId 隔离 `ClientRuntime`

- 一个 app-server 进程、一个监听地址/传输，多客户端连接共享进程。
- 连接建立后先完成 `initialize`，从 `InitializeParams.clientId` 绑定客户端；之后所有请求、通知、审批、线程操作都经该客户端 runtime。
- 同 clientId 多连接共享同一 runtime/线程/事件；不同 clientId 之间不能互见线程、memory、state DB、配置或事件。
- home 与 SQLite 依然物理隔离到 `<client-home-root>/<clientId>`，但共享同一 OS 进程和 app-server 生命周期。

### 3.2 被否决的替代方案

| 方案 | 结论 | 原因 |
|---|---|---|
| 每个 clientId 启动独立 `codex app-server` 子进程 | 否决 | 不满足“多个 SDK clientId 共享 app-server 进程”的明确要求；进程数与客户端数线性增长 |
| 在未修改的上游 app-server 内用 `ClientInfo.Name` 或 thread config 动态切换 home | 否决 | 进程级 `ConfigManager`/`state_db`/`ThreadManager` 已固定；`thread/start.config` 无法改变 `config.codex_home`、SQLite 路径或 memory 根目录 |
| 只按线程设置 `memory_mode` | 不足以隔离 | 只影响是否写入，不隔离已有 memory、SQLite、文件、凭据和配置 |
| 共享 CODEX_HOME + 只过滤 `memory/status` | 不足 | memory 管线、线程存储、会话、state DB 仍跨 client 污染 |

## 4. Fork 改造设计（`yuzhichang/codex`）

建议在 fork 新建分支（例如 `feat/client-isolation`），从当前 SDK 的 pin `rust-v0.180.0`（`cc8ab2ea5`）创建，避免与 fork `main` 的协议漂移混在一起；若确定直接升级整个 fork 基线，另起协议/子模块 bump 任务（见 §9 开放问题）。

### 4.1 协议扩展（app-server-protocol）

在 `app-server-protocol/src/protocol/v1.rs`（`InitializeParams` 当前位于 `29-33` 行）增加可选字段，JSON 使用 camelCase：

```rust
#[derive(Serialize, Deserialize, Debug, Clone, PartialEq, Default, JsonSchema, TS)]
#[serde(rename_all = "camelCase")]
pub struct InitializeParams {
    pub client_info: ClientInfo,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub capabilities: Option<InitializeCapabilities>,
    /// 多客户端模式下的 SDK clientId；单客户端模式必须省略。
    #[serde(default, skip_serializing_if = "Option::is_none")]
    #[ts(optional = nullable)]
    pub client_id: Option<String>,
}
```

`InitializeResponse`（当前 `76-88` 行）增加结果声明，`codex_home` 在多客户端模式下返回请求客户端的 home：

```rust
pub struct InitializeResponse {
    pub user_agent: String,
    /// 多客户端模式下为请求 clientId 对应的 CODEX_HOME；单客户端模式仍为进程 home。
    pub codex_home: AbsolutePathBuf,
    pub platform_family: String,
    pub platform_os: String,
    /// 仅多客户端模式返回，用于 SDK 校验服务端确实理解 clientId。
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub client_id: Option<String>,
    #[serde(default, skip_serializing_if = "std::ops::Not::not")]
    pub client_isolation: bool,
}
```

规则：

- `clientId` 是独立字段，不复用 `ClientInfo.Name`：后者是上游 originator/HTTP header 值，可能所有客户端都传应用名（SDK 默认 `codex-go-sdk`），且进程首次写入后全局生效（`initialize_processor.rs:84-176`），不适合作为目录键。
- `clientId` 非空时必须满足安全字符集（建议 `[A-Za-z0-9][A-Za-z0-9._-]{0,127}`；禁止 `.`/`..`/`/`/`\`/控制字符)。非法时 `initialize` 返回 `invalid params`。
- 多客户端模式（`--client-home-root` 已设置）下缺失/非法 `clientId` 必须拒绝初始化，不静默落到默认共享 home。
- 单客户端模式（无 `--client-home-root`）保持上游行为；`clientId` 可选且被忽略（或仅记录），`clientIsolation=false`。
- 同步更新生成的 JSON schema/types fixtures（`app-server-protocol/schema/json/` 及 TS/JSON schema 测试），确保 `cargo test` 的 schema 生成测试通过。

### 4.2 多客户端启动参数与 home 布局

fork 在 `app-server/src/main.rs` 的 `AppServerArgs` 增加：

| 参数 | 说明 |
|---|---|
| `--client-home-root <DIR>` | 必填时启用多客户端模式；每个 clientId 的 home 为 `<DIR>/<clientId>`。必须是真实目录（拒绝 symlink；root 不存在时创建，POSIX mode `0700`） |
| `--client-seed-home <DIR>` | 可选；新建客户端 home 时按固定白名单复制初始文件；不提供则客户端 home 需由调用方预置。建议白名单仅 `config.toml`、`auth.json`（若存在），绝不复制 memory/session/sqlite/AGENTS.md |
| `--client-idle-timeout <SECS>`（可选） | 无连接、无线程、无活跃 turn、无后台 memory 任务时的 runtime 回收超时；见 §4.3 |
| `--allow-unauthenticated-client-id`（可选，仅本地/开发） | 允许无连接认证时信任客户端自报的 `clientId`；默认在非本地/网络 transport 上禁止，见 §5 |

目录布局（每个客户端）：

```text
<client-home-root>/
└── <clientId>/                  # 该客户端的 CODEX_HOME（mode 0700）
    ├── config.toml              # 预置或由 --client-seed-home 复制
    ├── auth.json                # 若 seed/auth 隔离策略提供
    ├── AGENTS.md                # 可选；不自动从 seed 复制
    ├── memories/ 或 memories_v2/ # memory 文件产物（由 memory.version/自动选择决定）
    ├── memories_1.sqlite        # V1 memory DB
    ├── memories_v2_1.sqlite     # V2 memory DB（lazy）
    ├── state_5.sqlite / logs_2.sqlite / queue_1.sqlite / ...
    ├── sessions/                # rollout
    └── ...
```

必须处理的进程级环境陷阱：

- 上游 `resolve_sqlite_home_env` 读取进程级 `CODEX_SQLITE_HOME`（`core/src/config/mod.rs:301-311`）并允许 `config.toml` 的 `sqlite_home` 覆盖它（`core/src/config/mod.rs:4640-4648`）。多客户端 fork 不得让所有客户端共用这个路径：在构造每个客户端的 `Config` 时强制把 `sqlite_home` 固定为客户端 home（并忽略/覆盖宿主 `CODEX_SQLITE_HOME`），同时把 `log_dir` 固定到客户端 home 内（例如 `<home>/log`），或对违反隔离的配置报错。
- 校验 `config.toml` 中任何外部路径不指向其他客户端 home；至少 `sqlite_home`、`log_dir` 的覆盖优先于客户端配置。集成测试需断言 `state_5.sqlite`、`memories_*.sqlite`、`memories_v2_1.sqlite` 实际落在各自 home 下。
- 每个客户端 home 的权限 `0700`、文件 `0600`；拒绝 symlink/path traversal；多客户端进程之外如果还有另一个 app-server 指向同一 root，使用 `<root>/.locks/<clientId>.lock` 独占文件锁防止两个进程同时打开同一客户端 home。

### 4.3 ClientRuntime 与服务拆分

fork 建议在 `app-server/src/lib.rs`（当前 `run_main_with_transport_options` 在 `510-` 行附近，连接循环与 `MessageProcessor` 创建在 `1030-` 之后）和 `app-server/src/message_processor.rs` 之间增加一层：

```text
AppServer (process-wide)
├── transport / connection registry / ConnectionSessionState
├── outgoing router / analytics / remote control / daemon metrics / process shutdown
├── ClientRegistry: HashMap<ClientId, Arc<ClientRuntime>>
│   └── ClientRuntime(clientId, home)
│       ├── Config + ConfigManager（客户端 codex_home + 服务端 CLI overrides）
│       ├── AuthManager（客户端 auth.json / 账号）
│       ├── StateRuntime / StateDbHandle（客户端 sqlite_home）
│       ├── ThreadManager / ThreadStore / execution services / skills+plugins / environments
│       ├── 请求处理器（thread/turn/config/account/memory/...）
│       ├── memory startup task / memory workspace 访问
│       ├── first_session_chat_model（首次 thread/start 记录并持久化）
│       └── client-scoped 日志/缓存/在线 turn 计数
```

关键改造点：

1. **连接绑定客户端**：
   - `ConnectionSessionState` 或外层连接表新增 `client_id: Option<ClientId>`。
   - 收到 `initialize` 请求时，外层先从 `InitializeParams.client_id` 验证并取得 `Arc<ClientRuntime>`（必要时创建 home/seed/runtime），再交给该 runtime 的 initialize 处理器；成功后把连接标记到该 `clientId`。
   - 之后该连接的所有请求、取消、审批响应、通知订阅只路由到同一个 `ClientRuntime`；未初始化连接的请求按上游拒绝；已初始化连接不能切换客户端。
   - 同 `clientId` 的新连接复用已有 runtime（共享线程/事件），其通知/审批仅送给该客户端的连接。

2. **进程级对象的客户端化**（每个 `ClientRuntime` 一份）：
   - `ConfigManager`：用客户端 `codex_home` 构造；保留服务端启动时的 `cli_overrides`（包括 memory 开关/版本，但**不包含** per-client 的 `memories.extract_model` / `memories.consolidation_model`）和 managed config loader 语义；按客户端缓存。
   - `StateRuntime`/`StateDbHandle`：为每个客户端调用独立的 `SqliteConfig` 初始化（确认 `sqlite_config().home()` 为客户端 home）；所有 state/memories/goals/queue/thread_history DB 均独立。注意关闭 runtime 时关闭连接池。
   - `ThreadManager`/`ThreadStore`、`CodexHomeUserInstructionsProvider`、`EnvironmentManager`、`AuthManager`、skills/plugins watcher、扩展与 tools cache、queue/goal/guardian 等所有从 `config.codex_home` 或 `state_db` 派生的对象：每客户端独立构造，避免跨客户端共享 SQLite、技能目录、环境或凭据。
   - 请求处理器（现有 `ThreadRequestProcessor`、`TurnRequestProcessor` 等持有 `config`/`state_db`/`thread_manager` 字段）从“进程唯一实例”改为归属各自 `ClientRuntime`；外层路由按连接 clientId 调用对应实例，而不是在方法内部动态切换全局状态。
   - `ModelCatalog`、模型刷新 worker、`turn_cost_worker`、`log_db`、`TurnCache` 等若依赖 `codex_home`/`state_db`，也需按客户端构造或用 `(clientId, ...)` 作为缓存键；不要把客户端数据写入进程级共享缓存。
   - **首次 session chat model**：`ClientRuntime` 在该 client 第一个成功的 `thread/start` 上记录首次 session 传入的 chat model（优先 `ThreadStartParams.model`，未传则取该请求解析出的有效 chat model），作为 `first_session_chat_model` 保存到客户端 metadata（如 `<client-home>/client-meta.json` 或 state DB 的客户端元数据），且只在缺失时写入、后续 session 不覆盖。它仅用于 memory 启动时对空的 `memories.extract_model` / `memories.consolidation_model` 做 per-client 回退，不改变普通 chat 的模型选择；若 runtime 重启/回收，从 metadata 恢复。

3. **明确保持进程级共享的部分（并审计无客户端数据泄漏）**：
   - transport 监听/连接管理、`Outgoing` 传输通道（但必须只向目标客户端连接投递）、进程级 shutdown token、OTEL/tracing、远端控制/daemon 管理、进程安装 id/启动锁等。
   - `set_default_originator` 目前进程全局首次写入（`initialize_processor.rs:157-176`）；多客户端模式不再用它决定 home，只需避免它成为身份/隔离依据。`ClientInfo.Name` 继续用于 tracing/originator，但不能代替 `clientId`。
   - `remoteControl`、daemon recovery、`codex_home_metrics` 等只作用于服务进程 home 的功能明确不提供客户端数据；是否支持客户端级 remote control 单列后续。

4. **线程、事件与 RPC 的客户端归属**：
   - 每个 `ThreadManager`/`ThreadStore` 负责自己的线程 ID 集合；`thread/list`、`thread/loaded/list`、`thread/read`、`thread/resume`、`thread/fork`、`thread/delete`、`thread/archive/unarchive`、`thread/turns/list`、`thread/items/list`、`turn/start/steer/interrupt`、`review/start`、`thread/memory/read` 等只能解析当前连接客户端的线程，跨客户端 thread ID 视为不存在/拒绝。
   - `thread/resume` 的 `path` 参数必须限制在当前客户端 home 的 rollout 目录内，防止读取其他客户端的 rollout 文件。
   - `thread_created_rx` / thread listener attachment / 通知广播 / server-initiated approvals & elicitations / MCP event stream 等都要按 `clientId + connection` 过滤；不同客户端连接不得收到其他客户端的 `thread/*`、`turn/*`、approval 或事件。
   - `memory/status`、`memory/reset` 在协议中标记为 `serialization: global("memory")`（`common.rs:768-778`）；多客户端模式下语义改为“当前连接客户端内的全局”，序列化锁也按客户端区分。`memory/reset` 只能清当前客户端的 memory 表与 `memories/`、`memories_v2/`、`memories_extensions/`，不能触碰其他 home。
   - `config/read`、`config/value/write`、`config/batchWrite`、account/login、skills/plugins、externalAgentConfig/import、feedback/doctor 等所有访问 `codex_home`/`state_db` 的 RPC 均走当前客户端 runtime；审计表中的每个 handler 都要有隔离测试或明确标注“仅服务端 home”的例外。

5. **生命周期与资源上限**：
   - `ClientRegistry` 惰性创建 runtime；同一 clientId 复用；最后一个连接关闭且无加载线程/活跃 turn/后台 memory 完成后，可按 `--client-idle-timeout` 回收 runtime 并关闭 SQLite pools（只释放内存资源，不删除磁盘 home）。memory 后台任务持有 runtime 引用，不能在其运行中被回收。
   - 为避免大量客户端耗尽 FD/内存，增加可配置 `--max-client-runtimes`（或运维侧限制）；超限时返回可诊断错误而不是无界增长。
   - 进程 drain/shutdown 的 running-turn/active-admission 计数需汇总所有客户端；`daemon_recovery_snapshot`、连接清理等外循环逻辑按 `connection -> clientId` 处理。
   - 每个客户端 runtime 需要自己的后台 worker（models refresh、turn cost、skills watcher 等）或在共享 worker 中以 clientId 为键，明确其关闭顺序。

### 4.4 memory 启用与跨客户端语义

在共享 app-server 启动时通过现有 `-c` 覆盖开启 memory 功能；fork 的 `ConfigManager` 要把服务端 `cli_overrides` 传给每个客户端的配置加载，但**不得在服务端全局传入 `memories.extract_model` / `memories.consolidation_model`**：

```bash
codex app-server \
  --listen unix:///run/codex-app-server.sock \
  --client-home-root /var/lib/codex-clients \
  --client-seed-home /home/zhichyu/.codex \
  -c features.memories=true \
  -c memories.generate_memories=true \
  -c memories.use_memories=true \
  -c memories.version=v2
```

每个客户端的 memory 模型配置示例（`<client-home-root>/<clientId>/config.toml`）：

```toml
[memories]
# 为空/省略时分别回退到该 client 首次创建 session 时传入的 chat model
extract_model = "group/zc-flash"
consolidation_model = "group/zc-flash"
```

### memory 模型解析顺序（per-client）

`extract_model` 与 `consolidation_model` **各自独立**按以下顺序解析：

1. 当前 client 专属 `Config.memories.extract_model` / `Config.memories.consolidation_model`（来自各自 home 的 `config.toml`，或当前连接的 `config/value/write`/`config/batchWrite`；空白字符串按空处理）。
2. 该 client **首次创建 session 时传入的 chat model**：在 `ClientRuntime` 处理该 client 的第一个成功 `thread/start` 时记录。优先取 `ThreadStartParams.model`；若该请求未显式传 `model`，取该请求解析出的有效 chat model。该值对同一 client 是 sticky 的（后续 session 传入不同 chat model 不覆盖），并持久化到该 client 的 metadata（例如 `<client-home>/client-meta.json` 或 state DB 元数据），以便 runtime 回收/进程重启后仍保持“首次 session”语义。
3. 仅在以上两者都不可得时（例如损坏/旧版本 home 且首次操作不是 `thread/start`），防御性回退到当前触发 memory 的线程有效模型，并记录 warning；上游 provider 默认 `gpt-6-luna` / `gpt-6.1-terra` 仅作为最后的兼容兜底，不应作为正常路径（本地 magpie 等自定义网关通常不存在这些模型）。

实现落点：fork 在调用 `start_memories_startup_task` 前（或等价 memory 启动上下文）解析上述 per-client 配置与首次 session chat model，把有效的 memory 模型写入本次 memory 启动使用的 config snapshot；`memories/write/src/phase1.rs:161-166` 与 `phase2.rs:364-370` 继续读取非空的 `config.memories.extract_model` / `consolidation_model` 即可，无需改变 memory 模块的对外协议。若 `--client-home-root` 模式下检测到服务端全局 `-c memories.extract_model` 或 `-c memories.consolidation_model`，fork 应拒绝启动/报错，避免覆盖 per-client 配置或造成跨客户端模型混用。

说明：

- `features.memories=true` 是 `Feature::MemoryTool`（key=`memories`）；`memories.generate_memories` / `use_memories` 默认上游为 true，但显式写入避免客户端配置覆盖成 false。
- `memories.extract_model` / `memories.consolidation_model` 为 per-client 设置；模型为空时按上述顺序使用首次 session 的 chat model，而不是把 provider 默认值作为优先回退。本机 `group/zc-flash` 是本地 magpie slug，既可作为 per-client `[memories]` 配置，也可由首次 `thread/start` 的 chat model 传入（如 SDK 首次 `StartThread` 使用 `WithThreadModel("group/zc-flash")`）。
- 新客户端 home 没有 `memories/` 时，feature 开启会自动选 V2（`core/src/config/mod.rs:3939-3952`）；示例显式 `memories.version=v2`，memory 文件位于 `<client-home>/memories_v2/`，summary 为 `<client-home>/memories_v2/memory_summary.md`；V1 SQLite `memories_1.sqlite` 可能在 `StateRuntime` 初始化时即创建，V2 SQLite 惰性创建，二者都必须在客户端 home 下。
- 启动触发：每个客户端的首次 **非 ephemeral 根线程 turn** 由 `turn_processor.rs:852-865` 异步调用 `start_memories_startup_task`；只有 Phase 2 成功生成 `memory_summary.md` 后，next turn 才会注入 memory 指令（`ext/memories/src/prompts.rs:30-63`）。`thread/memory/read` 在 summary 不存在/为空时返回 `summary: null`。
- 每个客户端的 `start_memories_startup_task` 必须收到该客户端的 `thread.config()`（`codex_home`=客户端 home）、该客户端的 `ThreadManager`、`AuthManager`/`ProviderAuthContext` 与 `state_db`；不得借用进程级 `config` 或进程级 `state_db`。这要求 §4.3 的 per-client runtime 先完成。
- memory 功能仍只有 `Feature::MemoryTool` 开启、非子 agent、state DB 可用时运行；多客户端共享同一 provider 账户时模型配额/限流仍是账户级共享，不是按 clientId 独立计费。
- 目前四个 memory RPC 仍是 upstream 的 `#[experimental]`；fork 保留其语义但将它们路由到客户端 runtime。SDK 按 R2 仍不提供 typed 方法；测试/运维如需 `memory/status`/`memory/reset`/`thread/memory/read` 仍须显式开启 `experimentalApi` 并使用 raw `Client.Call`（或另立实验 API 决策）。

### 4.5 per-client 设置 API（含 memory 模型）

#### 4.5.1 服务端 API（复用现有 config RPC + 只读 view）

多客户端模式下，所有配置读写都以**当前连接绑定的 clientId** 为作用域，而不是以进程 home 为作用域：

- 通用设置 API 继续使用现有 upstream 稳定 RPC：
  - `config/read`：读取当前 client 的 effective config。
  - `config/value/write`：写单个 key（`keyPath` + `value` + `mergeStrategy`）。
  - `config/batchWrite`：原子批量写多个 key（`edits`、`expectedVersion`、`reloadUserConfig`）。
  - 这些调用由当前连接的 `ClientRuntime` 的 `ConfigManager` 处理；目标文件固定为 `<client-home-root>/<clientId>/config.toml`。上游 `ConfigManager` 已用 `user_config_path()` 对 `file_path` 做等值校验（`codex/codex-rs/app-server/src/config_manager_service.rs:314-335`），因此 `file_path` 必须为当前 client 的 user config 或省略；其他路径必须拒绝，不能借 `file_path` 跨客户端写。
- 写入 `memories.extract_model` / `memories.consolidation_model`（keyPath 使用下划线原样形式，与上游 `config.toml` 字段一致）：
  - 非空字符串：设置该 client 的 memory 模型。
  - `null`（JSON null）或空字符串/仅空白：清除该 key 或归一为未设置，使该 client 回退到首次 session chat model；空字符串在 fork 校验层归一为清除，避免写入非法空模型。
  - `expectedVersion` 支持乐观锁；冲突返回 `ConfigVersionConflict`；`file_path` 不得指向其他文件；`managed` requirements 只读限制沿用上游 `ConfigRequirementReadonly`。
  - 写入后更新当前 `ClientRuntime` 的 effective config（`reloadUserConfig` 对当前 client runtime 生效，或 fork 在 config mutation 后主动刷新该 client 的配置缓存）；下一次 memory startup 使用新模型；已经启动中的 memory job 使用启动时快照，不受中途修改影响。其他 client 的配置和 runtime 完全不受影响。
  - `config/read` 的 `file_path`/origin 信息用于确认写入目标；为防止 SDK 解析不到 `memories` 字段，fork 在 `ConfigReadResponse` 增加只读的 `memories` 视图（或等价的 `config/memoryModels/read` RPC）：

```rust
#[derive(Serialize, Deserialize, Debug, Clone, PartialEq, JsonSchema, TS)]
#[serde(rename_all = "camelCase")]
pub struct MemoryModelSettingsView {
    /// 当前 client config 中显式配置的值；None/空表示未设置。
    pub configured_extract_model: Option<String>,
    pub configured_consolidation_model: Option<String>,
    /// 按 §4.4 顺序解析后的实际生效模型（config -> first-session chat model -> defensive fallback）。
    pub effective_extract_model: Option<String>,
    pub effective_consolidation_model: Option<String>,
    /// 解析来源：config / firstSessionChatModel / threadModel / providerDefault / unset。
    pub extract_model_source: String,
    pub consolidation_model_source: String,
    /// 该 client 首次 thread/start 记录的 chat model（尚未创建 session 时为 None）。
    pub first_session_chat_model: Option<String>,
}

pub struct ConfigReadResponse {
    pub config: Config,
    pub origins: HashMap<String, ConfigLayerMetadata>,
    pub layers: Option<Vec<ConfigLayer>>,
    #[serde(default, skip_serializing_if = "Option::is_none")]
    pub memories: Option<MemoryModelSettingsView>,
}
```

该 view 只读、由 fork 填充，不改变现有 `Config` 字段；单客户端模式可省略。写入仍走 `config/value/write`/`config/batchWrite`，避免新增重复的写路径和两套校验。`config/read` 响应里不要返回其他 client 的值或 home 路径。

#### 4.5.2 SDK API（`codex-app-server-go`）

在现有通用 `ConfigRead` / `ConfigValueWrite` / `ConfigBatchWrite` 之上增加类型化便捷 API（连接需已 `WithClientID` 或处于多客户端模式；操作隐式作用于当前连接的 clientId，不接受 `clientId` 参数，避免跨客户端写入）：

```go
type MemoryModelSettings struct {
    ExtractModel       string `json:"extractModel"`
    ConsolidationModel string `json:"consolidationModel"`
}

type MemoryModelSettingsPatch struct {
    // nil = 不修改；指向 ""（或仅空白）= 清除该 key，回退到首次 session chat model。
    ExtractModel       *string `json:"extractModel,omitempty"`
    ConsolidationModel *string `json:"consolidationModel,omitempty"`
}

type MemoryModelSettingsView struct {
    Configured  MemoryModelSettings `json:"configured"`
    Effective   MemoryModelSettings `json:"effective"`
    ExtractSource       string `json:"extractModelSource,omitempty"`
    ConsolidationSource string `json:"consolidationModelSource,omitempty"`
    FirstSessionChatModel string `json:"firstSessionChatModel,omitempty"`
}

func (c *Client) MemoryModelSettings(ctx context.Context) (MemoryModelSettingsView, error)
func (c *Client) SetMemoryModelSettings(ctx context.Context, patch MemoryModelSettingsPatch) (MemoryModelSettingsView, error)
```

行为：

- `MemoryModelSettings` 调用 `config/read` 并解析 `memories` 视图；如果连接未启用多客户端隔离或服务端响应没有该视图，返回 `ErrClientIsolationUnsupported`（不静默返回空值/进程默认值）。
- `SetMemoryModelSettings`：
  1. 读取当前 config/version（用于 `expectedVersion`）；
  2. 只为 patch 中非 nil 字段生成 `config/batchWrite` edit：非空字符串 → replace 字符串；空/空白 → replace `null`（清除 key）；
  3. 调用 `config/batchWrite`（`reloadUserConfig:true`），要求写入目标为当前 client 的 config；
  4. 重新 `config/read` 返回最新 `MemoryModelSettingsView`（包含 configured、effective 与 source）。
  - 冲突错误透传为可识别错误（例如 `ErrConfigVersionConflict` 或 `ConfigWriteErrorCode`），不自动覆盖并发修改。
  - `patch` 两个字段均 nil 时不做写入，直接返回当前读取视图。
- 通用任意设置仍由现有 `ConfigRead`/`ConfigValueWrite`/`ConfigBatchWrite` 提供；SDK 文档明确这些方法在多客户端连接上是 per-client 的，并给出写 `memories.extract_model`/`memories.consolidation_model` 与清空回退的示例。不新增全局 memory 模型设置方法。
- 如果需要按 client 一次性设置（而不是运行时修改），也可使用 per-client `config.toml` seed/预置；API 修改与配置文件修改遵循同一解析和并发语义。

### 4.6 配置、认证与 seed 策略

- 多客户端模式下，每个客户端的 `AuthManager` 读取自己的 `<home>/auth.json`，登录/账户 RPC 也只写当前客户端 home。
- `--client-seed-home <DIR>` 只在客户端 home 首次创建时复制固定白名单：`config.toml`、`auth.json`。禁止复制 `memories/`、`memories_v2/`、`memories_*.sqlite*`、`state_*.sqlite*`、`logs_*.sqlite*`、`sessions/`、`history.jsonl`、`extensions/`、`AGENTS.md`/`AGENTS.override.md`（全局指令若需要由客户端单独预置）。
- 未提供 `--client-seed-home` 且客户端 home 无 `config.toml`/`auth.json` 时，客户端仍可初始化，但后续模型/auth 行为遵循上游空 home 语义；生产部署应预置或显式 seed。seed 复制同源 `auth.json` 意味着客户端共享同一账户凭据，若需要账户隔离则不能 seed `auth.json`，改为各客户端独立登录或独立 provider token。
- seed 的 `config.toml` 若引用外部绝对路径（例如本机 `model_catalog_json = "/home/.../magpie-models.json"`），该文件是只读共享引用；严格隔离时由调用方复制并修改路径。`sqlite_home`/`log_dir` 即使写在 seed config 中也会被 per-client 强制覆盖（§4.2）。
- 进程级 `CODEX_HOME` 仍是服务自身启动/telemetry/daemon 等的 home；多客户端目录下不要把它当客户端 home 使用，除非显式 `--client-seed-home` 指向它。

## 5. 安全边界与信任模型

1. **clientId 不是认证**：`initialize.clientId` 由客户端声明。共享进程若监听 WS/HTTP/可达网络且无连接认证，任何客户端都可声称别人的 clientId 并访问其线程/memory。多客户端模式必须满足以下之一：
   - 仅绑定到受信任的本地 transport（本机 Unix socket/stdio 多路复用由受控网关持有），或
   - 使用连接认证绑定客户端：fork 在 `initialize` 校验 `ConnectionAuth`/bearer/API key 与 clientId 的映射（可配置 clientId 认证映射表或由网关在连接层注入身份）；无法认证时拒绝初始化，除非显式设置开发用 `--allow-unauthenticated-client-id`。
2. **CODEX_HOME 隔离不等于 OS 沙箱**：共享 app-server 进程能读所有客户端 home；客户端执行的 shell 也拥有进程权限。若客户端互不可信，需要对命令执行叠加 OS 用户/容器/文件系统权限策略，或按信任边界拆分 app-server 进程。本计划只保证 Codex 状态/memory/配置/线程的逻辑隔离。
3. **凭证**：seed/auth 共享账户会共享配额、账号状态和 provider token；客户端级认证隔离需独立 `auth.json`/token。日志/feedback/doctor 附件不得把客户端 A 的 home 路径或内容暴露给客户端 B（访问必须走当前客户端 runtime；进程级诊断只记录服务自身）。
4. **文件权限**：root/client home 0700、敏感文件 0600、拒绝 symlink/path traversal、standalone lock 防止另一个进程同时写同一 home。
5. **实验性 RPC**：`memory/reset` 只能在当前客户端内清空；`memory/status` 仅返回当前客户端；`thread/memory/read` 仅读当前客户端 home。SDK 默认不声明 `experimentalApi`（R2）。
6. **managed/requirements 配置**：若宿主要求强制 `sqlite_home` 或全局 log 目录，per-client 强制覆盖与 managed requirements 的优先级需明确；冲突时多客户端初始化应报错而非静默共享目录。

## 6. SDK 改造设计（`codex-app-server-go`）

1. **submodule / schema 同步**：
   - fork 实现并提交后，将 `codex` submodule gitlink 显式更新到 fork 的 feature commit（单独提交、可审阅）；运行 `make sync` 从 fork 导出协议 schema/边界数据，更新 `internal/protocol/schema`、`gen/method-surface.json` 等生成物；运行 `make generate-types` / `generate-client`（如字段影响生成类型）并修复 conformance。
   - 此步骤是刻意的协议扩展/子模块 bump，不是自动跟随上游；保留现有 pin 校验机制；记录 fork commit 与 upstream 基线 commit。
2. **`WithClientID`**：
   ```go
   func WithClientID(id string) Option
   ```
   - 校验与 fork 相同的安全字符集；空/非法在 `New()` 返回错误。
   - 在自动 `initialize` 请求的 `InitializeParams` 中发送 `clientId`（新增字段），并保持 `WithClientInfo`/`ClientInfo` 原语义不变；不与 `ClientInfo.Name` 混用。
   - `WithClientID` 与现有 `Initialize` 自动握手、`WithAutoReconnect` 的 supervisor replay 兼容：重连时重放包含 `clientId` 的 `initialize`；新增测试断言重连后仍携带相同 `clientId`。
   - 手动调用 `Client.Initialize` 的调用方可直接在 `InitializeParams` 设置 `ClientID`；SDK 类型/字段名与 fork schema 对齐。
3. **服务端支持校验（防静默回退）**：
   - `InitializeResponse` 新增 `clientIsolation`/`clientId` 字段（Go 结构体可能需在 `internal/protocol/schema/client_types_gen.go` 与生成物同步更新；当前 `InitializeResponse` 已有 `CodexHome`）。
   - 当 `WithClientID` 已设置但服务端响应 `clientIsolation != true`（旧上游服务器/未启用 `--client-home-root`）时，SDK 返回明确错误（如 `ErrClientIsolationUnsupported`），不得继续在共享默认 home 上静默工作。
   - 可选暴露 `Client.CodexHome()` 或由调用方从 `InitializeResponse.CodexHome` 验证每个 clientId 的 home 不同；不新增进程管理逻辑。
4. **SDK 不再做的事**：不设置子进程 `CODEX_HOME`、不按 clientId 启动独立进程、不引入每客户端目录管理选项（这些由共享服务器 fork 负责）；既有 `WithStdioProcess` 仍可运行在单客户端模式（此时 `WithClientID` 不适合用于隔离，SDK 可拒绝或由服务端返回不支持）。
5. **per-client memory 模型与设置 API**：SDK 不新增全局 memory 模型选项；per-client 值由 client home 的 `config.toml` 或该客户端的 `config/value/write`、`config/batchWrite` 管理，并通过 `Client.MemoryModelSettings` / `SetMemoryModelSettings`（§4.5）提供类型化读取/原子修改、空值清除回退、乐观锁与 `memories` effective view；字段为空时由该 client 首次 `StartThread` 的 chat model 回退（SDK 示例可用 `WithThreadModel("group/zc-flash")`）。`WithThreadConfigOverride` 是 thread 级 overlay，不应用于设置 per-client memory 模型。
6. **示例与文档**：
   - README/docs 增加“共享 app-server 多客户端模式”章节：如何启动 fork server（`--client-home-root`、`--client-seed-home`、memory 全局开关，以及 per-client `[memories]` 模型配置与首次 session chat model 回退）、SDK 连接示例（`WithClientID("client-a")` / `("client-b")`，通过同一 WS/Unix transport）、`InitializeResponse.CodexHome` 校验、memory 首次 turn 说明。
   - 说明 `ClientInfo.Name` 与 `clientId` 的区别、`WithClientID` 必须在多客户端服务器上使用、认证绑定要求、CODEX_HOME 隔离非 OS 沙箱。

## 7. 任务分解与验收

### 7.1 Fork 侧（`yuzhichang/codex`）

| 编号 | 任务 | 验收标准 |
|---|---|---|
| F1 | 协议扩展：`InitializeParams.clientId`、`InitializeResponse.{clientId,clientIsolation}`、`codex_home` 客户端化；schema/fixtures 更新 | `cargo test` schema/序列化测试通过；旧客户端省略 `clientId` 时单客户端兼容；多客户端缺失/非法 `clientId` 报错 |
| F2 | 启动参数与 home/seed/权限/锁：`--client-home-root`、`--client-seed-home`、路径校验、seed allowlist、强制 `sqlite_home`/`log_dir` 覆盖 | 单元/集成测试覆盖合法/非法 ID、symlink、权限、seed 不复制 memory/session/sqlite/AGENTS.md、`CODEX_SQLITE_HOME` 不泄漏、每客户端 DB 位于各自 home |
| F3 | `ClientRuntime`/`ClientRegistry` 拆分与路由：per-client config/auth/state_db/thread_manager/environment/skills/plugins/processors；连接初始化绑定客户端；多连接同 ID 复用 | 同进程两个 clientId 的 `initialize.codexHome` 不同；同 ID 多连接共享线程；不同 ID 线程/RPC/事件互不可见；跨客户端 `thread/resume(path)`、threadId、approval/notification 全部拒绝/隔离 |
| F4 | 全局 RPC 客户端化 + 设置 API：`memory/status`、`memory/reset`、`thread/memory/read`、`thread/memoryMode/set`、config/account/skills/plugins/externalAgentConfig/feedback 等所有 codex_home/state_db 访问路径；`config/read` 返回 `memories` 视图；`config/value/write`/`config/batchWrite` 按当前 client 写 `<client-home>/config.toml`，支持 `memories.extract_model`/`memories.consolidation_model` 的设置/清除和 `file_path` 越界拒绝 | 每客户端 memory 状态/重置/读取互不污染；审计表列出的每个 RPC 有隔离测试；`memory/reset(A)` 后 B 的 memory/DB 保留；通过 `config/value/write`/`batchWrite` 修改 A 的 memory 模型只改 A 的 config 和视图，B 不受影响；`null`/空值清除后 `memories` 视图显示 first-session 回退；`expectedVersion` 冲突和越界 `file_path` 被拒绝 |
| F5 | Memory 管线接入客户端 runtime：`turn_processor` 使用客户端 `ThreadManager`/`config`/`auth`/`state_db`；服务端 `-c features.memories=true` 等全局 memory 开关传入每个 `ConfigManager`，但 `memories.extract_model` / `memories.consolidation_model` 严格 per-client；实现首次 session chat model 捕获与回退；V1/V2 路径验证 | 客户端首次非 ephemeral turn 触发各自 memory startup；各 home 内生成自己的 `stage1_outputs`/SQLite/`memories_v2/memory_summary.md`；`memory_summary.md` 存在时各客户端注入各自 memory 指令，缺失时为空；两个字段各自独立优先取 per-client config，空时取该 client 首次 session chat model（后续 session 不覆盖、重启后仍保留）；服务端全局 `-c memories.extract_model`/`consolidation_model` 在多客户端模式下被拒绝；用 `group/zc-flash` 或 mock provider 验证请求使用正确模型 |
| F6 | 生命周期/资源限制：idle runtime 回收（不删除 home、不打断后台 memory）、`--max-client-runtimes`、shutdown 汇总所有客户端、日志/缓存/worker 归属审计 | 无连接/无任务时 runtime 可回收并释放 SQLite 连接；关闭 server 等待/终止所有客户端活跃 turn；资源上限测试；无进程级泄漏 |
| F7 | Rust 测试、文档与 fork 提交 | `cargo test`（app-server + protocol + state + memories 相关）与新增多客户端集成测试通过；fork feature 分支有清晰 commit；不合并无关分支 |

### 7.2 SDK 侧（`codex-app-server-go`）

| 编号 | 任务 | 验收标准 |
|---|---|---|
| S1 | 更新 `codex` submodule 到 fork feature commit；`make sync` / schema types 更新；conformance 修复 | `make check-codex-submodule` 通过；`make conformance-strict`、`typecheck` 等门禁通过；gitlink 变更独立可审阅 |
| S2 | 实现 `WithClientID`、`InitializeParams.ClientID`、`InitializeResponse` 新字段与启动时校验；`ErrClientIsolationUnsupported`；auto-reconnect 重放保留 clientId；实现 `Client.MemoryModelSettings` / `SetMemoryModelSettings`（per-client view、原子 patch、空值清除、expectedVersion 冲突处理） | 单测断言 wire `clientId`、非法 ID 拒绝、旧 server 响应缺失 `clientIsolation` 报错、重连后重放包含 clientId；API 单测覆盖原子写入两个字段、null/空清除回退、nil 字段不改、读取 configured/effective/source、冲突与不支持错误 |
| S3 | 共享进程集成测试/示例 | 同一 fork app-server 进程通过同一 transport 接受两个 SDK client（不同 `WithClientID`）；`InitializeResponse.CodexHome` 不同；线程/事件/审批/memory RPC 隔离；同 ID 双连接共享；未传 clientId 被多客户端 server 拒绝；客户端 A/B 通过 `SetMemoryModelSettings`/`MemoryModelSettings` 修改/读取各自配置，互不影响，清除后 effective 回退到各自 first-session chat model |
| S4 | 文档与示例更新（README/docs/api-reference/examples） | 示例可复现：启动共享 fork server（memory 开启，`group/zc-flash`，client home root+seed），两个 SDK client 连接并验证隔离；文档说明信任边界与回退错误 |
| S5 | 回归与质量门禁 | `go test ./...`、`go test -race ./...`、`make ci`、`make conformance-strict`、`make check-codex-submodule` 全绿；无未登记的 schema 生成物漂移 |

## 8. 测试矩阵（必须覆盖）

| 场景 | 预期 |
|---|---|
| 单客户端模式（无 `--client-home-root`） | 完全保持上游行为；现有 `codex-app-server-go` 测试与协议一致 |
| 多客户端：A/B 两个 clientId 同一进程 | 各自 `initialize.codexHome` 不同，目录/DB/memory/session 独立 |
| 多客户端：同 clientId 两个连接 | 共享 runtime/线程/事件；线程可见性与同一客户端一致 |
| 跨客户端 threadId / `thread/resume(path)` / `thread/fork` / turn 操作 | 返回 not found/invalid，不泄漏路径/内容；不产生跨客户端事件 |
| 通知与 server-initiated request | 只送达同客户端连接；approval/elicit 不跨客户端；连接关闭清理不误删他客户端 |
| memory 管线 | A turn 触发 A 的 memory；A 有 `memory_summary.md` 时 A 注入、B 不注入；B 首次触发独立启动；`memory/reset` 只清 A |
| memory 模型（per-client + 首次 session 回退） | A/B 各自 `[memories]` 模型不同时，各客户端的 Phase 1/Phase 2 请求分别使用自己的模型；字段为空时分别使用该 client 首次 `thread/start` 的 chat model；后续 session 传不同 chat model 不改变既有首次模型；runtime 回收/重启后仍保持；服务端全局 model `-c` 在多客户端模式被拒绝 |
| per-client 设置 API | `Client.MemoryModelSettings` 返回当前 client 的 configured/effective/source；`SetMemoryModelSettings` 原子更新 `memories.extract_model`/`consolidation_model`（nil 不改、空值清除、字符串设置），写入 `<client-home>/config.toml` 且只影响当前 client；`expectedVersion` 冲突/只读 requirements/越界 `file_path` 被拒绝；清除后 effective 回退到 first-session chat model；旧服务端缺少 `memories` view 时返回 `ErrClientIsolationUnsupported` |
| 全局环境变量/配置 | 宿主 `CODEX_SQLITE_HOME` 被 per-client 覆盖；seed `sqlite_home`/`log_dir` 不逃逸；无外部路径读取 |
| seed/权限/路径 | 只复制白名单；不复制 memory/session/DB/AGENTS.md；symlink/非法 clientId 报错；700/600 |
| 未授权网络 clientId | 默认拒绝（或按认证映射）；显式开发开关才允许自报身份 |
| 旧 SDK/旧 server 兼容 | 旧服务器缺 `clientIsolation` 时 SDK `WithClientID` fail-fast；不带 `WithClientID` 的旧调用不变 |
| 资源/关闭 | 多客户端 shutdown 汇总活跃 turn；idle runtime 可回收且后台 memory 不丢/不越界；达到 max runtime 有明确错误 |

## 9. 文档与示例

- Fork 侧文档：多客户端启动参数、client home 结构、seed 白名单、认证绑定、managed requirements 交互、memory 开启参数与首轮触发说明、已知限制（非 OS 沙箱、resource limits）。
- SDK 侧：`WithClientID` 用法、与 `WithClientInfo` 的区别、错误 `ErrClientIsolationUnsupported`、同一共享 server 的两个 client 示例、通过 `InitializeResponse.CodexHome` 验证隔离；`ConfigRead`/`ConfigValueWrite`/`ConfigBatchWrite` 的 per-client 语义，以及 `MemoryModelSettings` / `SetMemoryModelSettings` API 的设置、清除回退、并发冲突语义与示例。
- 本地示例命令（用户本机配置）：
  ```go
  clientA, _ := codexgo.New(
      codexgo.WithWSTransport(ctx, "ws://127.0.0.1:PORT"),
      codexgo.WithClientID("client-a"),
  )
  clientB, _ := codexgo.New(
      codexgo.WithWSTransport(ctx, "ws://127.0.0.1:PORT"),
      codexgo.WithClientID("client-b"),
  )
  ```
  服务端示例包含 `--client-seed-home "$HOME/.codex"`（只 seed `config.toml`/`auth.json`），并且**不在服务端 `-c` 中设置 memory 模型**：模型来自每个 client home 的 `[memories] extract_model/consolidation_model`，为空时由该客户端首次 `StartThread` 的 chat model（例如 `codexgo.WithThreadModel("group/zc-flash")`）回退；说明 `group/zc-flash` 是本地 `magpie` slug，换 provider 时替换。

## 10. 风险与开放问题

| 项 | 说明 | 建议 |
|---|---|---|
| Fork 基线 | fork `main` 当前为另一上游同步提交（`7eed30a`），SDK pin 为 `rust-v0.180.0`（`cc8ab2ea5`）；直接在 main 上做会混入协议差异 | 从当前 pin 建 feature 分支；若必须用 fork main，先单列协议升级与 schema sync 任务 |
| clientId 认证 | 共享网络进程的 clientId 可被冒充；仅靠自报无法隔离不可信客户端 | 多客户端模式默认要求连接认证绑定 clientId；本地受控 transport 才允许显式开发开关 |
| per-client 服务粒度 | `MessageProcessor` 当前是单进程单实例；拆分涉及连接循环、outgoing 路由、线程监听、shutdown、后台 worker，改动面大 | 按 §7 分阶段：先协议/home + F3 隔离核心，再接 memory F5、生命周期 F6；每步加隔离回归测试 |
| 资源占用 | 每客户端独立 `StateRuntime` 多个 SQLite pool/线程池；大量客户端可能耗尽 FD/内存 | 惰性创建、复用同 clientId、空闲回收、上限保护、监控；超限时明确报错 |
| seed 与 auth | seed `auth.json` 会把同一账户凭据共享给所有客户端，配额/账号状态共享 | 默认不隐式 seed；文档化；需要独立账户时不 seed auth，改用每客户端登录/token |
| memory 模型/版本 | 客户端希望各自配置 memory 模型；为空时需使用首次 session chat model；自定义 provider 默认 `gpt-6-luna`/`gpt-6.1-terra` 可能不存在；新 home 自动 V2 与旧 V1 不同 | `memories.extract_model` / `consolidation_model` 从各 client 的 config 读取（禁用服务器全局模型 `-c`）；各自为空时回退该 client 首次 `thread/start` 的 chat model 并持久化；显式 `memories.version=v2`；失败查 job `last_error` |
| 全局对象泄漏 | origin/originator、analytics、remote control、daemon recovery、日志/doctor 附件、模型缓存等可能跨客户端 | §4.3 列出共享/客户端化清单并逐项审计；新增 `cargo test` 隔离断言，不允许未审计的 `config.codex_home` 新用法 |
| managed requirements/宿主 env | `CODEX_SQLITE_HOME`、config 的 `sqlite_home`/`log_dir`、managed requirements 可能强制共享路径 | per-client 强制覆盖并在冲突时报错；集成测试覆盖宿主 env 干扰 |
| 子模块/协议同步 | fork 改动导致 SDK schema/gen 变更，需更新 gitlink；不能自动跟随上游 | 单独提交 gitlink/生成物；`make check-codex-submodule` 与 conformance 必须通过；记录 fork commit 与 upstream 基线 |
| memory 管线验证成本 | Phase 1/2 需要模型响应、异步、可能触发配额 guard；完整 memory e2e 耗时且依赖 mock provider | Rust 测试用 mock provider/临时 home 验证触发与路径；SDK e2e 做单/双客户端核心隔离，完整 memory 产物流转作为可选慢测 |

## 11. 明确不做/后续

1. 不采用“每 clientId 一个进程”作为本需求实现（仅保留单客户端旧模式兼容）。
2. 不修改 upstream `openai/codex`；改动限定在 `yuzhichang/codex` fork 的 feature 分支，并显式同步到 SDK。
3. 不把 experimental memory RPC 纳入 SDK 默认 typed API（R2）；如需，另立设计并显式 opt-in。
4. 不承诺 OS 级/工作区级客户端隔离；共享进程的客户端信任边界、认证绑定须在部署层满足。
5. 不自动迁移现有 `~/.codex` memory 数据到客户端 home；需要迁移时由调用方显式导入。
