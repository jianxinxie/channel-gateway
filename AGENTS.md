# AGENTS.md

## 1. 项目名称

channel `-gateway`

## 2. 项目定位

本项目是一个面向抖音 / 小红书的社媒评论与私信网关。

第一版核心目标不是做完整客服系统，而是先跑通：

```text
评论监听
  ↓
高意向评论识别
  ↓
公开评论回复，引导用户主动私信
  ↓
用户主动私信
  ↓
LLM bot 自动回复
  ↓
沉淀线索
```

项目后续会作为 OpenClaw Agent Runtime 的渠道接入层。

第一版先实现独立 LLM 私信 bot，后续再切换到 OpenClaw Agent。

---

## 3. 第一版核心闭环

### 3.1 闭环一：评论区引导用户主动私信

```text
用户评论：多少钱？
  ↓
系统识别为高意向评论
  ↓
系统公开回复评论：
“可以的，私信我回复「价格」，我把详细信息发你～”
  ↓
生成线索记录
```

注意：这里是公开评论回复，不是主动私信。

### 3.2 闭环二：用户主动私信后的 LLM bot 自动回复

```text
用户主动进入私信 / 发送私信
  ↓
平台 webhook 推送私信事件
  ↓
系统创建 private_message_session
  ↓
系统保存 inbound private_message
  ↓
系统调用 LLM 生成回复
  ↓
policy 检查
  ↓
系统发送私信回复
  ↓
系统保存 outbound private_message
```

### 3.3 明确禁止的错误链路

第一版不要实现下面这种链路：

```text
用户评论
  ↓
系统直接主动私信用户
```

只允许：

```text
用户评论
  ↓
系统公开评论回复，引导用户主动私信
  ↓
用户主动私信
  ↓
bot 自动回复
```

---

## 4. 技术栈

使用 Go 实现核心网关。

```text
语言：Go
Web 框架：Gin
数据库：PostgreSQL
ORM：GORM
缓存 / 锁：Redis
运行方式：单进程，多 goroutine
配置：env + yaml
容器：Docker + docker compose
私信 bot：OpenAI-compatible LLM API
后续 Agent：OpenClaw Agent
```

第一版不要拆微服务。

---

## 5. 运行方式

第一版只使用一个 Go 进程。

不要拆成 `api` 进程和 `worker` 进程。

一个 Go 进程内通过多个 goroutine 启动所有模块：

```text
一个 Go 进程
  ├── HTTP API goroutine
  ├── 评论同步 goroutine
  ├── 评论回复任务 worker goroutine
  ├── 私信事件处理 goroutine
  ├── 私信 LLM bot worker goroutine
  ├── Outbox 发送 goroutine
  ├── token 刷新 goroutine
  └── graceful shutdown 监听
```

默认运行模式：

```env
RUN_MODE=all
```

第一版只需要实现 `RUN_MODE=all`。

后续可以预留：

```text
all     // 同时启动 HTTP API、scheduler、worker，第一版默认
api     // 只启动 HTTP API，后续预留
worker  // 只启动后台 worker，后续预留
```

---

## 6. 第一版必须实现

```text
1. Go 项目基础结构
2. 单进程启动
3. 多 goroutine worker
4. graceful shutdown
5. PostgreSQL 初始化
6. Redis 初始化
7. 数据库 migration
8. social_accounts 账号表
9. social_posts 作品表
10. social_comments 评论表
11. reply_rules 评论回复规则表
12. reply_tasks 评论回复任务表
13. lead_records 线索表
14. private_message_sessions 私信会话表
15. private_messages 私信消息表
16. direct_message_reply_tasks 私信回复任务表
17. outbox_jobs 发送任务表
18. 抖音 Provider 抽象
19. 抖音 MockProvider
20. 小红书 MockProvider 占位
21. 抖音 OAuth URL 生成接口
22. 抖音 OAuth callback 接收接口
23. access_token / refresh_token 加密存储
24. mock 账号创建接口
25. mock 作品同步
26. mock 评论同步
27. 评论去重
28. 高意向评论识别
29. 评论区公开回复生成
30. 评论回复内容引导用户主动私信
31. 评论回复风控
32. 评论回复任务审批
33. Outbox 发送评论回复
34. 线索记录生成
35. 私信 webhook 接口
36. mock 私信事件接口
37. 私信会话创建
38. 私信消息入库
39. 私信 LLM 回复生成
40. 私信回复风控
41. 私信回复 Outbox
42. 私信人工接管
43. 后续 OpenClaw Agent 接入预留
44. docker-compose 本地启动
45. README 文档
46. 基础测试
```

---

## 7. 第一版不做

```text
1. 不做完整客服坐席系统
2. 不做完整管理后台 UI
3. 不做小红书真实 API
4. 不做抖音非官方抓包
5. 不做小红书非官方抓包
6. 不使用个人 cookie 模拟登录
7. 不做浏览器自动化批量操作
8. 不监听未授权账号评论
9. 不监听竞品账号评论
10. 不在用户只评论后主动私信用户
11. 不绕过平台限制发私信
12. 不做复杂多租户权限
13. 不做复杂审核流
14. 不做复杂 CRM
15. 不做复杂知识库
```

---

## 8. 项目目录结构

请按下面结构创建项目：

```text
social-comment-gateway/
  AGENTS.md
  README.md
  go.mod
  go.sum
  Dockerfile
  docker-compose.yml
  .env.example

  cmd/
    server/
      main.go

  configs/
    config.yaml.example

  internal/
    bootstrap/
      app.go
      config.go
      db.go
      redis.go
      logger.go
      shutdown.go

    adapters/
      provider.go

      douyin/
        adapter.go
        oauth.go
        posts.go
        comments.go
        comment_reply.go
        direct_message.go
        webhook.go
        mock.go

      xiaohongshu/
        adapter.go
        mock.go

    accounts/
      model.go
      repository.go
      service.go
      handler.go

    posts/
      model.go
      repository.go
      service.go
      handler.go

    comments/
      model.go
      repository.go
      service.go
      handler.go
      intent.go

    replies/
      model.go
      repository.go
      service.go
      handler.go
      rule_engine.go
      generator.go
      policy.go

    leads/
      model.go
      repository.go
      service.go

    direct_messages/
      model.go
      repository.go
      service.go
      handler.go
      generator.go
      llm_generator.go
      fallback_generator.go
      openclaw_generator.go
      prompt.go
      bot.go
      policy.go

    outbox/
      model.go
      repository.go
      service.go
      worker.go

    scheduler/
      comment_sync_worker.go
      reply_task_worker.go
      direct_message_worker.go
      outbox_worker.go
      token_refresh_worker.go

    middleware/
      auth.go
      request_id.go
      recovery.go

    pkg/
      crypto/
        token_crypto.go
      errors/
        errors.go
      response/
        response.go

  migrations/
    001_init.sql

  docs/
    api.md
    douyin.md
    xiaohongshu.md
```

---

## 9. 单进程启动要求

`cmd/server/main.go` 需要实现单进程启动。

参考伪代码：

```go
func main() {
    app := bootstrap.NewApp()

    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()

    g, ctx := errgroup.WithContext(ctx)

    g.Go(func() error {
        return app.StartHTTPServer(ctx)
    })

    g.Go(func() error {
        return app.StartCommentSyncWorker(ctx)
    })

    g.Go(func() error {
        return app.StartReplyTaskWorker(ctx)
    })

    g.Go(func() error {
        return app.StartDirectMessageWorker(ctx)
    })

    g.Go(func() error {
        return app.StartOutboxWorker(ctx)
    })

    g.Go(func() error {
        return app.StartTokenRefreshWorker(ctx)
    })

    app.WaitForShutdown(cancel)

    if err := g.Wait(); err != nil {
        app.Logger.Error("server stopped with error", "error", err)
    }
}
```

要求：

```text
1. 所有 goroutine 都必须接受 context
2. 收到 SIGINT / SIGTERM 后优雅退出
3. HTTP Server 要支持 Shutdown
4. worker 不能 panic
5. worker 内部错误只记录日志，不导致整个进程退出
6. 数据库初始化失败可以直接退出
7. Redis 初始化失败可以直接退出
8. 所有外部 HTTP 请求必须设置 timeout
```

---

## 10. Provider 抽象

所有平台都必须实现统一接口。

新增文件：

```text
internal/adapters/provider.go
```

定义：

```go
package adapters

import (
    "context"
    "time"
)

type SocialProvider interface {
    Code() string

    BuildOAuthURL(ctx context.Context, req BuildOAuthURLRequest) (string, error)
    ExchangeCode(ctx context.Context, req ExchangeCodeRequest) (*TokenResult, error)
    RefreshToken(ctx context.Context, req RefreshTokenRequest) (*TokenResult, error)

    ListPosts(ctx context.Context, req ListPostsRequest) (*ListPostsResult, error)
    ListComments(ctx context.Context, req ListCommentsRequest) (*ListCommentsResult, error)

    ReplyComment(ctx context.Context, req ReplyCommentRequest) (*ReplyCommentResult, error)

    ParseWebhook(ctx context.Context, req ParseWebhookRequest) (*ParseWebhookResult, error)
    SendDirectMessage(ctx context.Context, req SendDirectMessageRequest) (*SendDirectMessageResult, error)
}

type BuildOAuthURLRequest struct {
    TenantID    string
    RedirectURI string
    State       string
}

type ExchangeCodeRequest struct {
    Code        string
    RedirectURI string
}

type RefreshTokenRequest struct {
    RefreshToken string
}

type TokenResult struct {
    AccessToken      string
    RefreshToken     string
    ExpiresAt        time.Time
    ExternalAccountID string
    AccountName      string
    Scopes           []string
}

type ListPostsRequest struct {
    AccountID   string
    AccessToken string
    Cursor      string
    Limit       int
}

type PostItem struct {
    ExternalPostID string
    Title          string
    CoverURL       string
    PostURL        string
    PublishedAt    time.Time
    RawPayload     map[string]any
}

type ListPostsResult struct {
    Items      []PostItem
    NextCursor string
    HasMore    bool
}

type ListCommentsRequest struct {
    AccountID      string
    AccessToken    string
    ExternalPostID string
    Cursor         string
    Limit          int
}

type CommentItem struct {
    ExternalCommentID       string
    ParentExternalCommentID string
    ExternalUserID          string
    UserNickname            string
    Content                 string
    CommentedAt             time.Time
    RawPayload              map[string]any
}

type ListCommentsResult struct {
    Items      []CommentItem
    NextCursor string
    HasMore    bool
}

type ReplyCommentRequest struct {
    AccountID         string
    AccessToken       string
    ExternalPostID    string
    ExternalCommentID string
    ReplyText         string
}

type ReplyCommentResult struct {
    ExternalReplyID string
    RawPayload      map[string]any
}

type ParseWebhookRequest struct {
    Headers map[string]string
    Body    []byte
}

type ParseWebhookResult struct {
    Events []WebhookEvent
}

type WebhookEvent struct {
    EventID        string
    Provider       string
    EventType      string
    AccountID      string
    ExternalUserID string
    UserNickname   string
    Content         string
    RawPayload      map[string]any
    CreatedAt       time.Time
}

type SendDirectMessageRequest struct {
    AccountID      string
    AccessToken    string
    ExternalUserID string
    MessageType    string
    Content        string
}

type SendDirectMessageResult struct {
    ExternalMessageID string
    RawPayload        map[string]any
}
```

第一版必须实现：

```text
1. douyin.MockProvider
2. xiaohongshu.MockProvider
```

真实抖音 Provider 可以先保留接口，不要求完成真实 API。

---

## 11. 数据库设计

创建文件：

```text
migrations/001_init.sql
```

### 11.1 social_accounts

```sql
CREATE TABLE social_accounts (
    id UUID PRIMARY KEY,
    tenant_id UUID NOT NULL,
    provider VARCHAR(32) NOT NULL,
    account_name VARCHAR(255),
    external_account_id VARCHAR(255),
    access_token_encrypted TEXT,
    refresh_token_encrypted TEXT,
    scopes TEXT,
    status VARCHAR(32) NOT NULL DEFAULT 'active',
    config JSONB NOT NULL DEFAULT '{}',
    token_expires_at TIMESTAMPTZ,
    last_sync_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX idx_social_accounts_tenant_id ON social_accounts(tenant_id);
CREATE INDEX idx_social_accounts_provider ON social_accounts(provider);
CREATE INDEX idx_social_accounts_status ON social_accounts(status);
```

### 11.2 social_posts

```sql
CREATE TABLE social_posts (
    id UUID PRIMARY KEY,
    account_id UUID NOT NULL REFERENCES social_accounts(id),
    provider VARCHAR(32) NOT NULL,
    external_post_id VARCHAR(255) NOT NULL,
    title TEXT,
    cover_url TEXT,
    post_url TEXT,
    published_at TIMESTAMPTZ,
    last_comment_sync_at TIMESTAMPTZ,
    metadata JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    UNIQUE(account_id, external_post_id)
);

CREATE INDEX idx_social_posts_account_id ON social_posts(account_id);
CREATE INDEX idx_social_posts_provider ON social_posts(provider);
```

### 11.3 social_comments

```sql
CREATE TABLE social_comments (
    id UUID PRIMARY KEY,
    account_id UUID NOT NULL REFERENCES social_accounts(id),
    post_id UUID REFERENCES social_posts(id),
    provider VARCHAR(32) NOT NULL,
    external_comment_id VARCHAR(255) NOT NULL,
    parent_external_comment_id VARCHAR(255),
    external_user_id VARCHAR(255),
    user_nickname VARCHAR(255),
    content TEXT NOT NULL,
    intent VARCHAR(64),
    sentiment VARCHAR(64),
    status VARCHAR(32) NOT NULL DEFAULT 'new',
    raw_payload JSONB NOT NULL DEFAULT '{}',
    commented_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    UNIQUE(account_id, external_comment_id)
);

CREATE INDEX idx_social_comments_account_id ON social_comments(account_id);
CREATE INDEX idx_social_comments_post_id ON social_comments(post_id);
CREATE INDEX idx_social_comments_status ON social_comments(status);
CREATE INDEX idx_social_comments_intent ON social_comments(intent);
```

### 11.4 reply_rules

```sql
CREATE TABLE reply_rules (
    id UUID PRIMARY KEY,
    tenant_id UUID NOT NULL,
    name VARCHAR(255) NOT NULL,
    provider VARCHAR(32),
    keywords TEXT,
    intent VARCHAR(64),
    reply_template TEXT NOT NULL,
    priority INT NOT NULL DEFAULT 100,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX idx_reply_rules_tenant_id ON reply_rules(tenant_id);
CREATE INDEX idx_reply_rules_enabled ON reply_rules(enabled);
CREATE INDEX idx_reply_rules_priority ON reply_rules(priority);
```

### 11.5 reply_tasks

```sql
CREATE TABLE reply_tasks (
    id UUID PRIMARY KEY,
    comment_id UUID NOT NULL REFERENCES social_comments(id),
    account_id UUID NOT NULL REFERENCES social_accounts(id),
    provider VARCHAR(32) NOT NULL,
    reply_type VARCHAR(32) NOT NULL DEFAULT 'public_comment',
    reply_text TEXT NOT NULL,
    generated_by VARCHAR(32) NOT NULL,
    status VARCHAR(32) NOT NULL DEFAULT 'pending',
    risk_level VARCHAR(32) NOT NULL DEFAULT 'low',
    error_message TEXT,
    sent_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX idx_reply_tasks_account_id ON reply_tasks(account_id);
CREATE INDEX idx_reply_tasks_status ON reply_tasks(status);
CREATE INDEX idx_reply_tasks_comment_id ON reply_tasks(comment_id);
```

### 11.6 lead_records

```sql
CREATE TABLE lead_records (
    id UUID PRIMARY KEY,
    comment_id UUID REFERENCES social_comments(id),
    account_id UUID NOT NULL REFERENCES social_accounts(id),
    provider VARCHAR(32) NOT NULL,
    external_user_id VARCHAR(255),
    nickname VARCHAR(255),
    intent VARCHAR(64),
    lead_score INT NOT NULL DEFAULT 0,
    source_post_id UUID REFERENCES social_posts(id),
    guide_keyword VARCHAR(64),
    guide_reply_text TEXT,
    private_message_status VARCHAR(32) NOT NULL DEFAULT 'awaiting_user',
    status VARCHAR(32) NOT NULL DEFAULT 'new',
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX idx_lead_records_account_id ON lead_records(account_id);
CREATE INDEX idx_lead_records_status ON lead_records(status);
CREATE INDEX idx_lead_records_external_user_id ON lead_records(external_user_id);
```

### 11.7 private_message_sessions

```sql
CREATE TABLE private_message_sessions (
    id UUID PRIMARY KEY,
    account_id UUID NOT NULL REFERENCES social_accounts(id),
    provider VARCHAR(32) NOT NULL,
    external_user_id VARCHAR(255) NOT NULL,
    user_nickname VARCHAR(255),
    source_comment_id UUID REFERENCES social_comments(id),
    source_post_id UUID REFERENCES social_posts(id),
    lead_id UUID REFERENCES lead_records(id),
    status VARCHAR(32) NOT NULL DEFAULT 'open',
    bot_enabled BOOLEAN NOT NULL DEFAULT TRUE,
    bot_turn_count INT NOT NULL DEFAULT 0,
    last_message_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    UNIQUE(account_id, external_user_id)
);

CREATE INDEX idx_private_message_sessions_account_id ON private_message_sessions(account_id);
CREATE INDEX idx_private_message_sessions_status ON private_message_sessions(status);
CREATE INDEX idx_private_message_sessions_external_user_id ON private_message_sessions(external_user_id);
```

### 11.8 private_messages

```sql
CREATE TABLE private_messages (
    id UUID PRIMARY KEY,
    session_id UUID NOT NULL REFERENCES private_message_sessions(id),
    account_id UUID NOT NULL REFERENCES social_accounts(id),
    provider VARCHAR(32) NOT NULL,
    direction VARCHAR(32) NOT NULL,
    sender_type VARCHAR(32) NOT NULL,
    message_type VARCHAR(32) NOT NULL DEFAULT 'text',
    content TEXT,
    raw_payload JSONB NOT NULL DEFAULT '{}',
    external_message_id VARCHAR(255),
    created_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX idx_private_messages_session_id ON private_messages(session_id);
CREATE INDEX idx_private_messages_account_id ON private_messages(account_id);
CREATE INDEX idx_private_messages_created_at ON private_messages(created_at);
```

### 11.9 direct_message_reply_tasks

```sql
CREATE TABLE direct_message_reply_tasks (
    id UUID PRIMARY KEY,
    session_id UUID NOT NULL REFERENCES private_message_sessions(id),
    inbound_message_id UUID REFERENCES private_messages(id),
    account_id UUID NOT NULL REFERENCES social_accounts(id),
    provider VARCHAR(32) NOT NULL,
    reply_text TEXT,
    generated_by VARCHAR(32) NOT NULL DEFAULT 'llm',
    status VARCHAR(32) NOT NULL DEFAULT 'pending',
    risk_level VARCHAR(32) NOT NULL DEFAULT 'low',
    error_message TEXT,
    sent_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX idx_dm_reply_tasks_session_id ON direct_message_reply_tasks(session_id);
CREATE INDEX idx_dm_reply_tasks_account_id ON direct_message_reply_tasks(account_id);
CREATE INDEX idx_dm_reply_tasks_status ON direct_message_reply_tasks(status);
```

### 11.10 outbox_jobs

```sql
CREATE TABLE outbox_jobs (
    id UUID PRIMARY KEY,
    job_type VARCHAR(64) NOT NULL,
    payload JSONB NOT NULL,
    status VARCHAR(32) NOT NULL DEFAULT 'pending',
    retry_count INT NOT NULL DEFAULT 0,
    max_retry_count INT NOT NULL DEFAULT 5,
    next_retry_at TIMESTAMPTZ,
    error_message TEXT,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX idx_outbox_jobs_status ON outbox_jobs(status);
CREATE INDEX idx_outbox_jobs_job_type ON outbox_jobs(job_type);
CREATE INDEX idx_outbox_jobs_next_retry_at ON outbox_jobs(next_retry_at);
```

---

## 12. 状态枚举

### 12.1 social_accounts.status

```text
active
disabled
expired
error
```

### 12.2 social_comments.status

```text
new
ignored
reply_created
manual_required
replied
failed
```

### 12.3 reply_tasks.status

```text
pending
manual_required
approved
sent
failed
skipped
```

### 12.4 lead_records.status

```text
new
guided
private_message_received
converted
ignored
```

### 12.5 lead_records.private_message_status

```text
awaiting_user
received
not_required
unknown
```

### 12.6 private_message_sessions.status

```text
open
handoff
closed
blocked
```

### 12.7 private_messages.direction

```text
inbound
outbound
```

### 12.8 private_messages.sender_type

```text
user
bot
human
system
```

### 12.9 direct_message_reply_tasks.status

```text
pending
manual_required
approved
sent
failed
skipped
```

### 12.10 outbox_jobs.status

```text
pending
processing
retrying
succeeded
failed
```

### 12.11 outbox_jobs.job_type

```text
reply_comment
send_direct_message
```

---

## 13. 评论高意向识别

新增文件：

```text
internal/comments/intent.go
```

第一版用关键词识别即可。

高意向关键词：

```text
价格
多少钱
怎么收费
费用
报名
预约
体验
怎么参加
怎么买
怎么购买
链接
地址
课程
资料
教程
文档
案例
私信
详情
咨询
```

意图分类：

```text
price      // 价格咨询
signup     // 报名预约
resource   // 资料领取
purchase   // 购买咨询
general    // 默认高意向
risk       // 高风险
unknown    // 未识别
```

高风险关键词：

```text
投诉
骗子
退款
举报
违法
黑心
差评
垃圾
```

---

## 14. 评论区引导私信回复

评论回复必须是公开评论回复，不是私信。

### 14.1 价格咨询

关键词：

```text
价格
多少钱
怎么收费
费用
```

回复：

```text
可以的，私信我回复「价格」，我把详细信息发你～
```

### 14.2 报名预约

关键词：

```text
报名
预约
体验
怎么参加
```

回复：

```text
收到啦，私信我回复「报名」，我发你完整流程～
```

### 14.3 资料领取

关键词：

```text
资料
教程
文档
案例
```

回复：

```text
可以，私信我回复「资料」，我把资料发你～
```

### 14.4 购买咨询

关键词：

```text
怎么买
怎么购买
链接
地址
```

回复：

```text
可以了解，私信我回复「购买」，我发你详细方式～
```

### 14.5 默认高意向

回复：

```text
方便的话私信我一下，我把详细介绍发你～
```

---

## 15. 评论回复风控

新增文件：

```text
internal/replies/policy.go
```

第一版至少检查：

```text
1. 回复不能为空
2. 回复长度不能超过 80 个中文字符
3. 禁止包含 http://
4. 禁止包含 https://
5. 禁止包含加微信
6. 禁止包含微信号
7. 禁止包含 VX
8. 禁止包含二维码
9. 禁止包含赌博
10. 禁止包含贷款
11. 禁止包含刷单
12. 禁止包含返现
13. 高风险评论不自动回复，进入 manual_required
```

评论回复默认不自动发送。

```env
AUTO_SEND_COMMENT_REPLY=false
```

---

## 16. 私信 LLM bot 设计

第一版私信 bot 使用 LLM 回复，不使用固定规则作为主回复方式。

但必须有兜底规则。

生成器结构：

```text
DirectMessageWorker
  ↓
DirectMessageReplyGenerator
  ├── LLMReplyGenerator              // 第一版默认
  ├── RuleBasedFallbackGenerator     // LLM 失败兜底
  └── OpenClawAgentReplyGenerator    // 后续接入 OpenClaw
```

---

## 17. 私信回复生成器接口

新增文件：

```text
internal/direct_messages/generator.go
```

定义：

```go
package direct_messages

import (
    "context"
    "time"
)

type DirectMessageReplyGenerator interface {
    Generate(ctx context.Context, req GenerateDirectMessageReplyRequest) (*GenerateDirectMessageReplyResult, error)
}

type GenerateDirectMessageReplyRequest struct {
    Provider       string
    AccountID      string
    SessionID      string
    ExternalUserID string
    UserNickname   string

    UserMessage    string
    RecentMessages []DirectMessageContextItem

    SourcePostTitle   string
    SourceCommentText string
    LeadIntent        string
    GuideKeyword      string

    BusinessGoal string
    Constraints  DirectMessageReplyConstraints
}

type DirectMessageContextItem struct {
    Direction  string
    SenderType string
    Content    string
    CreatedAt  time.Time
}

type DirectMessageReplyConstraints struct {
    MaxLength        int
    Tone             string
    NoURL            bool
    NoWechat         bool
    NoSensitiveWords bool
    MustBeNatural    bool
    ShouldGuideLead  bool
    ShouldAskQuestion bool
}

type GenerateDirectMessageReplyResult struct {
    ReplyText   string
    NeedHandoff bool
    Intent      string
    RiskLevel   string
    GeneratedBy string
    RawResponse  string
}
```

---

## 18. LLMReplyGenerator

新增文件：

```text
internal/direct_messages/llm_generator.go
```

第一版通过 OpenAI-compatible Chat Completions API 调用 LLM。

环境变量：

```env
DM_BOT_GENERATOR=llm

LLM_BASE_URL=http://localhost:11434/v1
LLM_API_KEY=
LLM_MODEL=qwen2.5:7b
LLM_TIMEOUT_SECONDS=20
```

要求：

```text
1. 不要把 provider 写死为 OpenAI
2. 只使用 OpenAI-compatible API 格式
3. 所有 HTTP 请求必须设置 timeout
4. LLM 调用失败时不能阻塞主流程
5. LLM 返回空内容时使用 fallback
6. LLM 回复必须经过 policy 检查
7. 不要在日志里打印完整用户隐私内容
```

OpenAI-compatible 请求格式：

```json
{
  "model": "qwen2.5:7b",
  "messages": [
    {
      "role": "system",
      "content": "system prompt..."
    },
    {
      "role": "user",
      "content": "user prompt..."
    }
  ],
  "temperature": 0.4,
  "max_tokens": 500
}
```

返回中取：

```text
choices[0].message.content
```

---

## 19. LLM Prompt

新增文件：

```text
internal/direct_messages/prompt.go
```

### 19.1 System Prompt

```text
你是一个抖音账号的私信客服助手，负责在用户主动私信后进行自然、简短、合规的回复。

你的目标：
1. 理解用户需求
2. 简短回复
3. 引导用户继续表达需求
4. 帮助商家沉淀有效线索
5. 不夸大承诺
6. 不发送站外联系方式
7. 不发送链接
8. 遇到投诉、退款、举报、辱骂、违法相关内容时转人工

回复要求：
- 使用中文
- 像真人运营，不要像机器人
- 单次回复不超过 300 个中文字符
- 不要包含 http:// 或 https://
- 不要引导加微信、VX、二维码
- 不要出现赌博、贷款、刷单、返现等内容
- 不确定时先追问一个简单问题
- 只输出最终要发送给用户的回复文本，不要解释
```

### 19.2 User Prompt 模板

```text
平台：{{provider}}
用户昵称：{{user_nickname}}
用户本次私信：{{user_message}}

来源作品标题：{{source_post_title}}
来源评论：{{source_comment_text}}
线索意图：{{lead_intent}}
引导关键词：{{guide_keyword}}

最近对话：
{{recent_messages}}

业务目标：
{{business_goal}}

约束：
- 最多 {{max_length}} 个中文字符
- 语气：{{tone}}
- 不要发送链接
- 不要引导加微信
- 不要包含敏感词
- 像真人客服一样自然回复

请生成一条适合直接发送给用户的私信回复。
只输出回复文本，不要解释。
```

---

## 20. RuleBasedFallbackGenerator

新增文件：

```text
internal/direct_messages/fallback_generator.go
```

当 LLM 调用失败、超时、返回空内容时使用。

兜底规则：

```text
价格 → 你好，价格会根据具体服务内容不同略有差异。你可以先告诉我你想了解哪一类，我给你发对应方案～
报名 → 可以的，我先了解一下你的需求，然后发你报名流程。你是想咨询线上服务还是线下体验？
资料 → 可以，我先发你一份基础介绍。你也可以告诉我你最想了解哪部分，我给你重点说明～
购买 → 可以的，我先确认一下你的需求，再给你合适的购买方式和注意事项～
默认 → 收到啦，我先帮你记录一下。你可以简单说下你的需求，我再给你更准确的建议～
```

---

## 21. OpenClawAgentReplyGenerator 预留

新增文件：

```text
internal/direct_messages/openclaw_generator.go
```

第一版只需要实现接口和配置，不要求真实打通。

环境变量：

```env
DM_BOT_GENERATOR=openclaw

OPENCLAW_AGENT_ENDPOINT=http://localhost:8088/api/agent/direct-message
OPENCLAW_AGENT_TOKEN=
OPENCLAW_AGENT_ID=
OPENCLAW_TIMEOUT_SECONDS=30
```

后续接入 OpenClaw 时，业务流程不变，只替换生成器：

```text
当前：
DirectMessageWorker → LLMReplyGenerator

后续：
DirectMessageWorker → OpenClawAgentReplyGenerator
```

OpenClaw 请求格式预留：

```json
{
  "agent_id": "agent_xxx",
  "channel": "douyin_private_message",
  "session_id": "session_xxx",
  "account_id": "account_xxx",
  "external_user_id": "user_xxx",
  "message": "用户私信内容",
  "context": {
    "provider": "douyin",
    "user_nickname": "用户昵称",
    "recent_messages": [],
    "source_post_title": "来源作品标题",
    "source_comment_text": "来源评论",
    "lead_intent": "price",
    "guide_keyword": "价格"
  },
  "constraints": {
    "max_length": 300,
    "tone": "自然、简短、像真人客服",
    "no_url": true,
    "no_wechat": true,
    "no_sensitive_words": true
  }
}
```

OpenClaw 返回格式预留：

```json
{
  "reply_text": "可以的，我先了解一下你的需求，再给你对应方案～",
  "need_handoff": false,
  "intent": "price",
  "risk_level": "low"
}
```

---

## 22. 私信回复风控

新增文件：

```text
internal/direct_messages/policy.go
```

私信回复必须经过 policy 检查。

检查规则：

```text
1. 回复不能为空
2. 回复长度不能超过 300 个中文字符
3. 禁止包含 http://
4. 禁止包含 https://
5. 禁止包含加微信
6. 禁止包含微信号
7. 禁止包含 VX
8. 禁止包含二维码
9. 禁止包含赌博
10. 禁止包含贷款
11. 禁止包含刷单
12. 禁止包含返现
13. 用户投诉、退款、举报、辱骂时转人工
14. 用户请求人工时转人工
15. bot 连续回复超过 5 轮仍未解决，转人工
```

用户消息命中以下关键词时，不调用 LLM，直接转人工：

```text
人工
客服
真人
电话
联系
投诉
退款
举报
骗子
违法
差评
垃圾
```

转人工动作：

```text
1. private_message_sessions.bot_enabled = false
2. private_message_sessions.status = handoff
3. 写入一条 system private_message
4. direct_message_reply_tasks.status = manual_required
5. 不创建 outbox_job
```

---

## 23. 核心业务流程

### 23.1 评论同步流程

```text
comment_sync_worker
  ↓
查询 active social_accounts
  ↓
同步账号作品列表
  ↓
同步每个作品下的新评论
  ↓
根据 external_comment_id 去重
  ↓
新增评论写入 social_comments
  ↓
识别高意向评论
  ↓
生成 reply_task
  ↓
生成 lead_record
```

### 23.2 评论回复任务流程

```text
reply_task_worker
  ↓
查询 pending reply_tasks
  ↓
如果 AUTO_SEND_COMMENT_REPLY=true 且 risk_level=low
  ↓
创建 outbox_job: reply_comment

如果 AUTO_SEND_COMMENT_REPLY=false
  ↓
等待人工 approve
```

### 23.3 评论回复 Outbox 流程

```text
outbox_worker
  ↓
查询 pending / retrying outbox_jobs
  ↓
job_type=reply_comment
  ↓
调用 provider.ReplyComment
  ↓
成功：reply_task.status=sent
  ↓
成功：social_comment.status=replied
  ↓
成功：lead_record.status=guided
```

### 23.4 私信 webhook 流程

```text
POST /api/v1/webhooks/douyin
  ↓
provider.ParseWebhook
  ↓
识别 direct_message.received / direct_message.entered
  ↓
创建或更新 private_message_session
  ↓
保存 inbound private_message
  ↓
如果是 direct_message.received
  ↓
创建 direct_message_reply_task
```

### 23.5 私信 LLM bot 回复流程

```text
direct_message_worker
  ↓
查询 pending direct_message_reply_tasks
  ↓
读取 private_message_session
  ↓
bot_enabled=false 则跳过
  ↓
读取最近 10 条 private_messages 作为上下文
  ↓
检查用户消息是否需要转人工
  ↓
不需要转人工则调用 DirectMessageReplyGenerator
  ↓
优先 LLMReplyGenerator
  ↓
LLM 失败则 RuleBasedFallbackGenerator
  ↓
policy 检查
  ↓
创建 outbox_job: send_direct_message
```

### 23.6 私信发送 Outbox 流程

```text
outbox_worker
  ↓
job_type=send_direct_message
  ↓
调用 provider.SendDirectMessage
  ↓
成功：direct_message_reply_task.status=sent
  ↓
成功：写入 outbound private_message
  ↓
成功：session.bot_turn_count + 1
  ↓
成功：session.last_message_at 更新
```

---

## 24. API 设计

### 24.1 Health

```text
GET /healthz
```

返回：

```json
{
  "status": "ok"
}
```

### 24.2 创建 mock 账号

```text
POST /api/v1/mock/accounts
```

请求：

```json
{
  "tenant_id": "00000000-0000-0000-0000-000000000001",
  "provider": "douyin",
  "account_name": "测试抖音号"
}
```

### 24.3 获取抖音 OAuth URL

```text
GET /api/v1/douyin/oauth/url?tenant_id=xxx&redirect_uri=xxx
```

### 24.4 抖音 OAuth callback

```text
GET /api/v1/douyin/oauth/callback?code=xxx&state=xxx
```

### 24.5 手动同步作品

```text
POST /api/v1/accounts/:account_id/sync-posts
```

### 24.6 手动同步评论

```text
POST /api/v1/accounts/:account_id/sync-comments
```

行为：

```text
1. 找到账号下所有作品
2. 调用 provider.ListComments
3. upsert social_comments
4. 对新增高意向评论创建 reply_task
5. 对高意向评论创建 lead_record
6. 返回新增评论数量
```

### 24.7 评论列表

```text
GET /api/v1/comments?account_id=xxx&status=new
```

### 24.8 评论回复任务列表

```text
GET /api/v1/reply-tasks?account_id=xxx&status=pending
```

### 24.9 审批评论回复任务

```text
POST /api/v1/reply-tasks/:id/approve
```

行为：

```text
1. 将 reply_task.status 改为 approved
2. 创建 outbox_job，job_type=reply_comment
```

### 24.10 跳过评论回复任务

```text
POST /api/v1/reply-tasks/:id/skip
```

### 24.11 线索列表

```text
GET /api/v1/leads?account_id=xxx&status=new
```

### 24.12 抖音 webhook

```text
POST /api/v1/webhooks/douyin
```

行为：

```text
1. 接收平台 webhook
2. 调用 provider.ParseWebhook
3. 如果是私信进入事件，创建 private_message_session
4. 如果是私信消息事件，保存 inbound private_message
5. 为入站私信创建 direct_message_reply_task
6. 返回 success
```

### 24.13 mock 私信事件

用于本地测试。

```text
POST /api/v1/mock/direct-messages
```

请求：

```json
{
  "account_id": "xxx",
  "external_user_id": "mock_user_001",
  "user_nickname": "测试用户",
  "content": "价格"
}
```

行为：

```text
1. 创建或更新 private_message_session
2. 创建 inbound private_message
3. 创建 direct_message_reply_task
4. 等待 direct_message_worker 处理
```

### 24.14 私信会话列表

```text
GET /api/v1/direct-message-sessions?account_id=xxx&status=open
```

### 24.15 私信消息列表

```text
GET /api/v1/direct-message-sessions/:session_id/messages
```

### 24.16 私信回复任务列表

```text
GET /api/v1/direct-message-reply-tasks?account_id=xxx&status=pending
```

### 24.17 人工接管私信会话

```text
POST /api/v1/direct-message-sessions/:session_id/handoff
```

行为：

```text
1. private_message_sessions.bot_enabled=false
2. private_message_sessions.status=handoff
3. 写入 system private_message
```

### 24.18 恢复 bot 接管

```text
POST /api/v1/direct-message-sessions/:session_id/enable-bot
```

行为：

```text
1. private_message_sessions.bot_enabled=true
2. private_message_sessions.status=open
3. 写入 system private_message
```

---

## 25. Worker 设计

所有 worker 都在同一个 Go 进程内通过 goroutine 启动。

### 25.1 comment_sync_worker

每 1 分钟执行一次。

```text
1. 查询 active social_accounts
2. 判断是否需要同步
3. 刷新快过期 token
4. 同步作品列表
5. 同步作品评论
6. 新评论入库
7. 为高意向评论创建 reply_task
8. 为高意向评论创建 lead_record
```

### 25.2 reply_task_worker

每 10 秒执行一次。

```text
1. 查询 pending reply_tasks
2. 如果 AUTO_SEND_COMMENT_REPLY=true 且 risk_level=low，创建 outbox_job
3. 如果 AUTO_SEND_COMMENT_REPLY=false，等待人工 approve
4. 高风险任务保持 manual_required
```

### 25.3 direct_message_worker

每 5 秒执行一次。

```text
1. 查询 pending direct_message_reply_tasks
2. 读取 private_message_session
3. 如果 bot_enabled=false，跳过
4. 读取最近 10 条 private_messages 作为上下文
5. 检查用户消息是否需要转人工
6. 如果需要转人工，更新 session.status=handoff
7. 如果不需要转人工，调用 DirectMessageReplyGenerator
8. LLM 失败时调用 RuleBasedFallbackGenerator
9. 回复经过 direct_messages/policy.go 检查
10. 如果通过检查，创建 outbox_job
11. 如果不通过检查，任务变为 manual_required
```

### 25.4 outbox_worker

每 10 秒执行一次。

```text
1. 查询 pending / retrying outbox_jobs
2. 如果 job_type=reply_comment，调用 provider.ReplyComment
3. 如果 job_type=send_direct_message，调用 provider.SendDirectMessage
4. 成功则更新对应任务状态
5. 成功则写入 outbound private_message
6. 失败则 retry_count + 1
7. 超过最大重试次数则标记 failed
```

### 25.5 token_refresh_worker

每 5 分钟执行一次。

```text
1. 查询快过期账号
2. 调用 provider.RefreshToken
3. 更新 token_expires_at
4. 失败则记录错误
```

---

## 26. 配置项

创建 `.env.example`：

```env
APP_ENV=dev
APP_PORT=8080
RUN_MODE=all

DATABASE_URL=postgres://postgres:postgres@localhost:5432/social_gateway?sslmode=disable
REDIS_ADDR=localhost:6379
REDIS_PASSWORD=
REDIS_DB=0

TOKEN_ENCRYPTION_KEY=change-me-32-bytes-key

DOUYIN_CLIENT_KEY=
DOUYIN_CLIENT_SECRET=
DOUYIN_REDIRECT_URI=http://localhost:8080/api/v1/douyin/oauth/callback
DOUYIN_USE_MOCK=true

XHS_USE_MOCK=true

AUTO_SEND_COMMENT_REPLY=false
AUTO_SEND_DIRECT_MESSAGE_REPLY=true

DM_BOT_GENERATOR=llm

LLM_BASE_URL=http://localhost:11434/v1
LLM_API_KEY=
LLM_MODEL=qwen2.5:7b
LLM_TIMEOUT_SECONDS=20

OPENCLAW_AGENT_ENDPOINT=
OPENCLAW_AGENT_TOKEN=
OPENCLAW_AGENT_ID=
OPENCLAW_TIMEOUT_SECONDS=30
```

说明：

```text
AUTO_SEND_COMMENT_REPLY=false：
评论区公开回复默认需要人工审批，避免公开评论翻车。

AUTO_SEND_DIRECT_MESSAGE_REPLY=true：
用户已经主动进入私信后，第一版允许 bot 自动回复。

DM_BOT_GENERATOR=llm：
第一版默认使用 LLM 回复私信。

DM_BOT_GENERATOR=openclaw：
后续切换到 OpenClaw Agent。
```

---

## 27. Docker Compose

`docker-compose.yml` 至少包含：

```text
postgres
redis
server
```

不要拆 `api` 和 `worker` 两个容器。

本地启动命令：

```bash
docker compose up -d
```

---

## 28. MockProvider 要求

`douyin.MockProvider` 必须支持：

```text
1. 返回 mock 作品列表
2. 返回 mock 评论列表
3. 支持 ReplyComment
4. 支持 ParseWebhook
5. 支持 SendDirectMessage
6. 支持模拟私信事件
7. 支持模拟发送失败
```

mock 评论示例：

```text
多少钱？
怎么报名？
有资料吗？
怎么买？
这个是不是骗人的？
```

预期：

```text
多少钱？             → 生成价格引导私信回复
怎么报名？           → 生成报名引导私信回复
有资料吗？           → 生成资料引导私信回复
怎么买？             → 生成购买引导私信回复
这个是不是骗人的？   → manual_required
```

mock 私信示例：

```text
价格
报名
资料
购买
人工
退款
```

预期：

```text
价格 → LLM 生成价格相关回复
报名 → LLM 生成报名相关回复
资料 → LLM 生成资料相关回复
购买 → LLM 生成购买相关回复
人工 → 转人工，不调用 LLM
退款 → 转人工，不调用 LLM
```

---

## 29. 开发顺序

请按下面顺序实现：

```text
1. 初始化 Go 项目
2. 创建目录结构
3. 实现配置加载
4. 实现 logger
5. 实现 DB 初始化
6. 实现 Redis 初始化
7. 实现 graceful shutdown
8. 创建 migration
9. 实现 model
10. 实现 repository
11. 实现 provider interface
12. 实现 douyin.MockProvider
13. 实现 xiaohongshu.MockProvider
14. 实现账号 service / handler
15. 实现作品 service / handler
16. 实现评论 service / handler
17. 实现高意向评论识别
18. 实现评论回复生成器
19. 实现评论回复 policy
20. 实现 reply_task service
21. 实现 lead service
22. 实现 direct_message session service
23. 实现 private_message service
24. 实现 DirectMessageReplyGenerator 接口
25. 实现 LLMReplyGenerator
26. 实现 RuleBasedFallbackGenerator
27. 实现 OpenClawAgentReplyGenerator 占位
28. 实现 direct message policy
29. 实现 outbox service
30. 实现 API routes
31. 实现 comment_sync_worker
32. 实现 reply_task_worker
33. 实现 direct_message_worker
34. 实现 outbox_worker
35. 实现 token_refresh_worker
36. 实现 docker-compose
37. 补充 README
38. 增加基础测试
```

---

## 30. 代码要求

```text
1. 每个 package 职责清晰
2. 不要把所有逻辑写在 handler 里
3. handler 只负责参数解析和返回
4. service 负责业务逻辑
5. repository 负责数据库
6. provider 负责平台 API
7. worker 负责定时任务
8. 所有外部请求必须有 timeout
9. 所有错误必须记录日志
10. 不要 panic
11. 不要硬编码 token
12. 不要明文打印 access_token
13. 不要明文打印 refresh_token
14. 不要把 mock 和真实 provider 混在一起
15. 所有状态字段使用常量定义
16. 所有创建数据使用 UUID
17. 所有时间字段使用 timestamptz
18. 所有用户输入都要做基本校验
19. LLM 失败不能导致 worker 崩溃
20. policy 不通过不能自动发送
```

---

## 31. 测试要求

至少添加以下测试：

```text
1. 高意向评论识别测试
2. 引导私信评论回复生成测试
3. 评论回复 policy checker 测试
4. comment 去重测试
5. mock provider 同步评论测试
6. 私信 session 创建测试
7. LLMReplyGenerator prompt 构造测试
8. LLM 返回空内容时 fallback 测试
9. LLM 超时时 fallback 测试
10. LLM 回复命中敏感词时 manual_required 测试
11. 用户请求人工时不调用 LLM 测试
12. 最近 10 条私信上下文注入测试
13. 私信 bot 回复生成测试
14. 用户请求人工转 handoff 测试
15. outbox 发送评论回复测试
16. outbox 发送私信回复测试
17. 单进程 worker 启停测试
18. DM_BOT_GENERATOR=llm 配置测试
19. DM_BOT_GENERATOR=openclaw 占位初始化测试
```

运行：

```bash
go test ./...
```

---

## 32. README 要求

`README.md` 必须说明：

```text
1. 项目是什么
2. 当前第一版支持什么
3. 当前第一版不支持什么
4. 为什么不能在用户只评论后主动私信
5. 评论区引导私信的流程
6. 用户主动私信后 LLM bot 自动回复的流程
7. 为什么使用单进程多 goroutine
8. 如何启动
9. 如何配置环境变量
10. 如何启用 mock provider
11. 如何测试评论区引导私信闭环
12. 如何测试私信 LLM bot 自动回复闭环
13. 如何手动审批评论回复任务
14. 如何触发人工接管
15. 后续如何接入真实抖音 API
16. 后续如何把 LLM bot 切换到 OpenClaw Agent
17. 后续如何扩展小红书 provider
```

---

## 33. 第一版验收标准

### 33.1 验收一：服务启动

```text
1. docker compose up -d
2. postgres 正常启动
3. redis 正常启动
4. server 一个进程正常启动
5. HTTP API 正常访问
6. 后台 goroutine 正常运行
7. GET /healthz 返回 ok
```

### 33.2 验收二：评论引导私信

```text
1. 创建 mock 抖音账号
2. 手动 sync-posts
3. 系统生成 mock 作品
4. 手动 sync-comments
5. 系统生成 mock 评论
6. 高意向评论生成 reply_task
7. reply_task 内容是公开评论回复
8. 回复内容引导用户主动私信
9. 高风险评论进入 manual_required
10. 人工 approve reply_task
11. outbox_worker 调用 mock provider.ReplyComment
12. reply_task.status=sent
13. social_comment.status=replied
14. lead_record.status=guided
```

### 33.3 验收三：用户主动私信后 LLM bot 自动回复

```text
1. 调用 POST /api/v1/mock/direct-messages
2. content=价格
3. 系统创建 private_message_session
4. 系统保存 inbound private_message
5. 系统创建 direct_message_reply_task
6. direct_message_worker 调用 LLMReplyGenerator
7. LLM 返回回复文本
8. policy 检查通过
9. 创建 outbox_job，job_type=send_direct_message
10. outbox_worker 调用 mock provider.SendDirectMessage
11. 系统保存 outbound private_message
12. direct_message_reply_task.status=sent
13. private_message_session.last_message_at 更新
```

### 33.4 验收四：LLM 失败时 fallback

```text
1. 配置错误的 LLM_BASE_URL
2. 调用 POST /api/v1/mock/direct-messages
3. content=价格
4. LLMReplyGenerator 返回 error
5. 系统调用 RuleBasedFallbackGenerator
6. fallback 回复通过 policy
7. 正常创建 outbox_job
8. 私信回复发送成功
```

### 33.5 验收五：转人工

```text
1. 调用 POST /api/v1/mock/direct-messages
2. content=人工
3. 系统识别用户请求人工
4. 不调用 LLM
5. private_message_sessions.bot_enabled=false
6. private_message_sessions.status=handoff
7. direct_message_reply_task.status=manual_required
8. 不创建 outbox_job
```

---

## 34. 后续扩展方向

第一版完成后，下一阶段再做：

```text
1. 抖音真实 OAuth 接入
2. 抖音真实评论 API 接入
3. 抖音真实私信 webhook 接入
4. 抖音真实私信发送接口接入
5. OpenClaw Agent 接管私信 bot 回复
6. 私信上下文长期记忆
7. 转人工后台 UI
8. 小红书 provider 接入
9. 管理后台 UI
10. 多租户权限
11. 账号配额和限流
12. 失败任务可视化
13. 运营数据报表
```

---

## 35. 最终交付说明

Codex 实现完成后，需要输出：

```text
1. 已完成的功能列表
2. 未完成的功能列表
3. 本地启动命令
4. 环境变量说明
5. 数据库 migration 说明
6. 测试命令
7. 主要接口说明
8. mock 测试流程
9. 下一步真实抖音 API 接入建议
10. 下一步 OpenClaw Agent 接入建议
```
