# ROADMAP

本文档基于根目录 `AGENTS.md` 梳理，用于指导 `channel-gateway` 第一版开发落地。

第一版目标不是完整客服系统，而是跑通两个最小闭环：

```text
评论监听 -> 高意向识别 -> 公开评论回复引导私信 -> 线索记录
用户主动私信 -> LLM bot 回复 -> 风控 -> Outbox 发送 -> 线索沉淀
```

## 1. 核心原则

1. 第一版只做单进程 Go 服务，默认 `RUN_MODE=all`。
2. 所有 HTTP API、scheduler、worker 都在同一个进程内通过 goroutine 启动。
3. 评论后只允许公开评论回复，引导用户主动私信。
4. 严禁实现“用户只评论后，系统直接主动私信用户”的链路。
5. 评论公开回复默认不自动发送，必须支持人工审批。
6. 用户主动进入私信后，第一版允许 bot 自动回复。
7. 所有外部平台能力必须走统一 `SocialProvider` 抽象。
8. 第一版优先使用 `douyin.MockProvider` 跑通闭环，小红书只做 MockProvider 占位。
9. LLM bot 使用 OpenAI-compatible Chat Completions API，不绑定具体厂商。
10. LLM 失败、超时、返回空内容时必须使用规则兜底，不能阻塞主流程。
11. 所有发送动作统一通过 `outbox_jobs` 执行，方便重试和状态追踪。
12. policy 不通过的评论回复或私信回复不得自动发送。

## 2. 里程碑总览

| 阶段 | 目标 | 主要产物 | 验收信号 |
| --- | --- | --- | --- |
| M0 | 项目骨架与运行底座 | Go module、目录结构、配置、logger、DB、Redis、graceful shutdown | `GET /healthz` 可用，单进程启动 |
| M1 | 数据模型与 migration | 10 张核心表、GORM models、repositories、状态常量 | migration 可执行，基础 CRUD 可测 |
| M2 | Provider 抽象与 Mock | `SocialProvider`、抖音 Mock、小红书 Mock 占位 | mock 作品、评论、评论回复、私信事件可用 |
| M3 | 评论区引导私信闭环 | 评论同步、高意向识别、公开回复生成、reply task、lead record | 高意向评论生成待审批公开回复任务 |
| M4 | 私信 LLM bot 闭环 | 私信 webhook、session、message、LLM/fallback/OpenClaw generator、policy、handoff | 用户主动私信后生成合规 bot 回复 |
| M5 | Outbox 与 worker 编排 | comment/reply/direct-message/outbox/token workers | worker 可优雅退出，发送任务可重试 |
| M6 | API、Docker 与文档 | REST API、docker-compose、README、接口文档 | 本地一条命令启动并完成 mock 验收 |
| M7 | 测试与发布前加固 | 单元测试、服务测试、闭环测试、失败场景测试 | `go test ./...` 通过 |

## 3. M0：项目骨架与运行底座

### 目标

先建立一个可以启动、可配置、可优雅关闭的 Go 服务，为后续业务模块提供稳定底座。

### 任务

- 初始化 `go.mod`、`cmd/server/main.go` 和指定目录结构。
- 实现 `internal/bootstrap`：
  - `config.go`：加载 env + yaml 配置。
  - `logger.go`：统一日志。
  - `db.go`：PostgreSQL 初始化，失败直接退出。
  - `redis.go`：Redis 初始化，失败直接退出。
  - `shutdown.go`：监听 `SIGINT` / `SIGTERM`。
  - `app.go`：组装依赖、注册 provider、启动 HTTP server 和 worker。
- 实现 Gin HTTP server：
  - `GET /healthz`
  - request id、recovery middleware。
- `cmd/server/main.go` 使用 `errgroup.WithContext` 启动：
  - HTTP API goroutine
  - comment sync worker goroutine
  - reply task worker goroutine
  - direct message worker goroutine
  - outbox worker goroutine
  - token refresh worker goroutine

### 验收

- `go run ./cmd/server` 可以启动。
- `GET /healthz` 返回 `{"status":"ok"}`。
- 收到退出信号后 HTTP server 调用 `Shutdown`。
- worker 接受 `context.Context`，退出时不 panic。

## 4. M1：数据模型与 migration

### 目标

把 V1 闭环需要的持久化状态全部落到 PostgreSQL，保证后续服务层和 worker 都围绕同一套状态机运行。

### 任务

- 创建 `migrations/001_init.sql`，包含：
  - `social_accounts`
  - `social_posts`
  - `social_comments`
  - `reply_rules`
  - `reply_tasks`
  - `lead_records`
  - `private_message_sessions`
  - `private_messages`
  - `direct_message_reply_tasks`
  - `outbox_jobs`
- 为每个业务包实现：
  - `model.go`
  - `repository.go`
  - 必要状态常量。
- 统一使用 UUID。
- JSON 字段使用 JSONB。
- 时间字段使用 `timestamptz`。
- 对去重字段建立唯一约束：
  - `social_posts(account_id, external_post_id)`
  - `social_comments(account_id, external_comment_id)`
  - `private_message_sessions(account_id, external_user_id)`

### 验收

- migration 可在空库执行成功。
- 所有表和索引与 `AGENTS.md` 规格一致。
- comment 去重、post upsert、session upsert 有测试覆盖。

## 5. M2：Provider 抽象与 Mock Provider

### 目标

先通过 provider abstraction 隔离平台差异，让核心业务流程不依赖真实抖音或小红书 API。

### 任务

- 新增 `internal/adapters/provider.go`，定义统一 `SocialProvider` 接口。
- 实现 `internal/adapters/douyin`：
  - OAuth URL 生成。
  - mock token exchange / refresh。
  - mock posts。
  - mock comments。
  - mock public comment reply。
  - mock direct message webhook parse。
  - mock direct message send。
  - mock 发送失败开关。
- 实现 `internal/adapters/xiaohongshu`：
  - `MockProvider` 占位。
  - 返回明确的 mock 或 unsupported 行为。
- provider registry 根据 `provider` code 获取实例。

### 验收

- `douyin.MockProvider` 能返回 mock 作品列表。
- `douyin.MockProvider` 能返回如下评论并触发预期分类：
  - `多少钱？` -> price
  - `怎么报名？` -> signup
  - `有资料吗？` -> resource
  - `怎么买？` -> purchase
  - `这个是不是骗人的？` -> risk/manual_required
- 小红书 mock provider 可以被注册，但不要求真实平台能力。

## 6. M3：评论区引导私信闭环

### 目标

实现从作品/评论同步到公开评论回复任务、线索记录的完整链路。

### 任务

- `posts`：
  - 同步账号作品。
  - upsert `social_posts`。
- `comments`：
  - 同步作品评论。
  - 根据 `external_comment_id` 去重。
  - 新增评论入库。
  - 实现 `intent.go` 关键词识别。
- `replies`：
  - 根据 intent 生成公开评论回复。
  - 回复必须引导用户主动私信。
  - 实现评论回复 policy：
    - 非空。
    - 不超过 80 个中文字符。
    - 禁止 URL、微信、二维码、赌博、贷款、刷单、返现等内容。
    - 高风险评论进入 `manual_required`。
  - 创建 `reply_tasks`。
- `leads`：
  - 为高意向评论创建 `lead_records`。
  - 默认 `private_message_status=awaiting_user`。
  - 记录 `guide_keyword` 和 `guide_reply_text`。

### 默认回复模板

| Intent | 公开评论回复 |
| --- | --- |
| price | 可以的，私信我回复「价格」，我把详细信息发你～ |
| signup | 收到啦，私信我回复「报名」，我发你完整流程～ |
| resource | 可以，私信我回复「资料」，我把资料发你～ |
| purchase | 可以了解，私信我回复「购买」，我发你详细方式～ |
| general | 方便的话私信我一下，我把详细介绍发你～ |

### 验收

- 手动同步 mock 评论后，高意向评论创建 `reply_tasks`。
- `reply_tasks.reply_type=public_comment`。
- 默认 `AUTO_SEND_COMMENT_REPLY=false` 时不自动发送。
- 高风险评论不生成自动发送任务，进入 `manual_required`。
- 每条高意向评论创建对应 `lead_records`。

## 7. M4：私信 LLM bot 闭环

### 目标

实现用户主动私信后的 session 创建、入站消息保存、bot 回复生成、风控和人工接管。

### 任务

- `direct_messages`：
  - 创建或更新 `private_message_sessions`。
  - 保存 inbound/outbound/system `private_messages`。
  - 创建 `direct_message_reply_tasks`。
  - 查询最近 10 条消息作为上下文。
- 实现 `DirectMessageReplyGenerator` 接口。
- 实现 `LLMReplyGenerator`：
  - 使用 OpenAI-compatible Chat Completions API。
  - 配置项：`LLM_BASE_URL`、`LLM_API_KEY`、`LLM_MODEL`、`LLM_TIMEOUT_SECONDS`。
  - HTTP client 必须设置 timeout。
  - 日志不得打印完整用户隐私内容。
- 实现 `RuleBasedFallbackGenerator`：
  - LLM 失败、超时、空回复时兜底。
- 实现 `OpenClawAgentReplyGenerator` 占位：
  - 保持接口兼容。
  - 后续可通过 `DM_BOT_GENERATOR=openclaw` 切换。
- 实现私信 policy：
  - 回复非空。
  - 不超过 300 个中文字符。
  - 禁止 URL、微信、二维码、赌博、贷款、刷单、返现等内容。
  - 用户请求人工、投诉、退款、举报、辱骂时直接转人工。
  - bot 连续回复超过 5 轮仍未解决时转人工。
- 人工接管动作：
  - `private_message_sessions.bot_enabled=false`
  - `private_message_sessions.status=handoff`
  - 写入 system message
  - `direct_message_reply_tasks.status=manual_required`
  - 不创建 outbox job

### 验收

- `POST /api/v1/mock/direct-messages` 可创建 session、inbound message、reply task。
- content=`价格` 时调用 LLM 或 fallback 生成回复。
- LLM 失败时 fallback 可继续生成回复。
- content=`人工` 或 `退款` 时不调用 LLM，直接 handoff。
- policy 不通过时任务进入 `manual_required`，不进入 outbox。

## 8. M5：Outbox 与 worker 编排

### 目标

把所有发送类动作收敛到 outbox worker，并让后台任务在同一个进程内稳定运行。

### 任务

- `comment_sync_worker`：
  - 每 1 分钟执行。
  - 查询 active accounts。
  - 同步作品和评论。
  - 创建 reply task 和 lead record。
- `reply_task_worker`：
  - 每 10 秒执行。
  - `AUTO_SEND_COMMENT_REPLY=true && risk_level=low` 时创建 `reply_comment` outbox job。
  - 默认等待人工 approve。
- `direct_message_worker`：
  - 每 5 秒执行。
  - 查询 pending DM reply tasks。
  - 执行 handoff 判断、LLM/fallback 生成、policy 检查。
  - 创建 `send_direct_message` outbox job。
- `outbox_worker`：
  - 每 10 秒执行。
  - 处理 `reply_comment` 和 `send_direct_message`。
  - 成功后更新业务状态。
  - 失败后重试，超过 `max_retry_count` 标记 failed。
- `token_refresh_worker`：
  - 每 5 分钟执行。
  - 刷新快过期账号 token。

### 验收

- worker 内部错误只记录日志，不导致进程退出。
- outbox job 成功发送评论回复后：
  - `reply_tasks.status=sent`
  - `social_comments.status=replied`
  - `lead_records.status=guided`
- outbox job 成功发送私信后：
  - `direct_message_reply_tasks.status=sent`
  - 写入 outbound private message
  - `private_message_sessions.bot_turn_count+1`
  - `private_message_sessions.last_message_at` 更新

## 9. M6：API、Docker 与文档

### 目标

提供本地可操作的 API 和一条命令启动环境，让 mock 闭环可以被完整验证。

### API 范围

- `GET /healthz`
- `POST /api/v1/mock/accounts`
- `GET /api/v1/douyin/oauth/url`
- `GET /api/v1/douyin/oauth/callback`
- `POST /api/v1/accounts/:account_id/sync-posts`
- `POST /api/v1/accounts/:account_id/sync-comments`
- `GET /api/v1/comments`
- `GET /api/v1/reply-tasks`
- `POST /api/v1/reply-tasks/:id/approve`
- `POST /api/v1/reply-tasks/:id/skip`
- `GET /api/v1/leads`
- `POST /api/v1/webhooks/douyin`
- `POST /api/v1/mock/direct-messages`
- `GET /api/v1/direct-message-sessions`
- `GET /api/v1/direct-message-sessions/:session_id/messages`
- `GET /api/v1/direct-message-reply-tasks`
- `POST /api/v1/direct-message-sessions/:session_id/handoff`
- `POST /api/v1/direct-message-sessions/:session_id/enable-bot`

### 配置与容器

- 创建 `.env.example`。
- 创建 `configs/config.yaml.example`。
- 创建 `Dockerfile`。
- 创建 `docker-compose.yml`，至少包含：
  - postgres
  - redis
  - server
- 不拆分 api/worker 容器。

### 文档

- 补充 `README.md`。
- 创建 `docs/api.md`。
- 创建 `docs/douyin.md`。
- 创建 `docs/xiaohongshu.md`。

### 验收

- `docker compose up -d` 可启动 postgres、redis、server。
- server 只有一个进程。
- mock 账号、mock 作品、mock 评论、mock 私信流程可通过 API 触发。

## 10. M7：测试与发布前加固

### 目标

覆盖关键规则、状态迁移、fallback、handoff、outbox 和单进程 worker 启停，降低第一版闭环翻车风险。

### 必测清单

- 高意向评论识别测试。
- 引导私信评论回复生成测试。
- 评论回复 policy checker 测试。
- comment 去重测试。
- mock provider 同步评论测试。
- 私信 session 创建测试。
- LLMReplyGenerator prompt 构造测试。
- LLM 返回空内容时 fallback 测试。
- LLM 超时时 fallback 测试。
- LLM 回复命中敏感词时 `manual_required` 测试。
- 用户请求人工时不调用 LLM 测试。
- 最近 10 条私信上下文注入测试。
- 私信 bot 回复生成测试。
- 用户请求人工转 handoff 测试。
- outbox 发送评论回复测试。
- outbox 发送私信回复测试。
- 单进程 worker 启停测试。
- `DM_BOT_GENERATOR=llm` 配置测试。
- `DM_BOT_GENERATOR=openclaw` 占位初始化测试。

### 验收

```bash
go test ./...
```

全部通过。

## 11. 推荐实现顺序

1. 初始化 Go 项目和目录结构。
2. 实现配置、logger、DB、Redis、graceful shutdown。
3. 创建 migration、models、repositories、状态常量。
4. 实现 provider interface 和 provider registry。
5. 实现 `douyin.MockProvider` 和 `xiaohongshu.MockProvider`。
6. 实现账号、作品、评论、线索基础 service。
7. 实现评论高意向识别、公开回复生成、评论回复 policy。
8. 实现 reply task service 和审批/跳过逻辑。
9. 实现私信 session/message/reply task service。
10. 实现 LLM、fallback、OpenClaw 占位 generator。
11. 实现私信 policy 和 handoff。
12. 实现 outbox service。
13. 注册 API routes。
14. 实现 5 个 worker。
15. 创建 Dockerfile、docker-compose、示例配置。
16. 补齐 README 和 docs。
17. 增加测试并跑通 `go test ./...`。

## 12. 第一版验收剧本

### 剧本 A：服务启动

1. 执行 `docker compose up -d`。
2. 确认 postgres、redis、server 正常。
3. 调用 `GET /healthz`。
4. 预期返回 `{"status":"ok"}`。
5. 发送退出信号，确认服务优雅关闭。

### 剧本 B：评论引导私信

1. 调用 `POST /api/v1/mock/accounts` 创建 mock 抖音账号。
2. 调用 `POST /api/v1/accounts/:account_id/sync-posts`。
3. 调用 `POST /api/v1/accounts/:account_id/sync-comments`。
4. 查询 `GET /api/v1/reply-tasks?account_id=xxx&status=pending`。
5. 确认高意向评论生成公开评论回复任务。
6. 确认回复内容是“私信我回复「价格/报名/资料/购买」”这类引导。
7. 确认高风险评论进入 `manual_required`。
8. 调用 `POST /api/v1/reply-tasks/:id/approve`。
9. 等待 outbox worker 发送。
10. 确认 reply task、comment、lead 状态更新。

### 剧本 C：用户主动私信后 bot 自动回复

1. 调用 `POST /api/v1/mock/direct-messages`，content=`价格`。
2. 确认创建 `private_message_session`。
3. 确认保存 inbound `private_message`。
4. 确认创建 `direct_message_reply_task`。
5. 等待 direct message worker 处理。
6. 确认调用 LLM 或 fallback 生成回复。
7. 确认 policy 通过后创建 `send_direct_message` outbox job。
8. 等待 outbox worker 发送。
9. 确认写入 outbound `private_message`。
10. 确认 DM reply task 状态为 `sent`。

### 剧本 D：LLM 失败时 fallback

1. 配置错误的 `LLM_BASE_URL`。
2. 调用 `POST /api/v1/mock/direct-messages`，content=`价格`。
3. 确认 LLM 调用失败不会阻塞 worker。
4. 确认使用 `RuleBasedFallbackGenerator`。
5. 确认 fallback 回复通过 policy 并进入 outbox。

### 剧本 E：人工接管

1. 调用 `POST /api/v1/mock/direct-messages`，content=`人工` 或 `退款`。
2. 确认不调用 LLM。
3. 确认 `private_message_sessions.bot_enabled=false`。
4. 确认 `private_message_sessions.status=handoff`。
5. 确认写入 system message。
6. 确认 `direct_message_reply_tasks.status=manual_required`。
7. 确认没有创建 outbox job。

## 13. 暂不进入第一版的事项

- 完整客服坐席系统。
- 完整管理后台 UI。
- 抖音非官方抓包。
- 小红书真实 API。
- 个人 cookie 模拟登录。
- 浏览器自动化批量操作。
- 未授权账号评论监听。
- 竞品账号评论监听。
- 用户只评论后的主动私信。
- 绕过平台限制发送私信。
- 复杂多租户权限。
- 复杂审核流。
- 复杂 CRM。
- 复杂知识库。

## 14. 后续扩展方向

第一版验收完成后，再进入以下方向：

- 抖音真实 OAuth 接入。
- 抖音真实评论 API 接入。
- 抖音真实私信 webhook 接入。
- 抖音真实私信发送接口接入。
- OpenClaw Agent 接管私信 bot 回复。
- 私信上下文长期记忆。
- 人工接管后台 UI。
- 小红书 provider 真实接入。
- 管理后台 UI。
- 多租户权限。
- 账号配额和限流。
- 失败任务可视化。
- 运营数据报表。

## 15. 当前待确认项

- Go module path 使用仓库名 `channel-gateway`，还是规格中的 `social-comment-gateway`。
- 第一版 migration 执行方式：应用启动自动执行，还是保留为手动执行。
- `TOKEN_ENCRYPTION_KEY` 的本地开发默认值是否只允许 `.env.example` 示例，不在代码中提供 fallback。
- mock provider 的发送失败开关通过 env、请求参数还是内部测试 hook 控制。

