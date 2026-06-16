# channel-gateway

面向抖音 / 小红书的社媒评论与私信网关。第一版目标是跑通两个最小闭环：

1. 评论监听 -> 高意向识别 -> 公开评论回复引导私信 -> 线索记录。
2. 用户主动私信 -> LLM/fallback bot 回复 -> 风控 -> Outbox 发送 -> 线索沉淀。

第一版只启动一个 Go 进程，`RUN_MODE=all`，HTTP API 和所有 worker 都在同一进程内通过 goroutine 运行。

## 本地启动

```bash
cp .env.example .env
docker compose up -d
```

服务入口：

- 后端 API: `http://localhost:8080`
- Health: `http://localhost:8080/healthz`

后端启动时会自动执行 `migrations/001_init.sql`。

如果本机已有 PostgreSQL / Redis / 其他服务占用默认端口，可以覆盖 compose 暴露端口：

```bash
POSTGRES_PORT=55432 REDIS_PORT=56379 SERVER_PORT=18080 WEB_PORT=15173 docker compose up -d
```

如果 Docker BuildKit 在拉取基础镜像 metadata 时遇到网络重置，可使用经典 builder：

```bash
DOCKER_BUILDKIT=0 COMPOSE_DOCKER_CLI_BUILD=1 docker compose up -d --build
```

前端控制台默认用本地 Vite 启动：

```bash
cd web
npm install
npm run dev
```

如果希望把前端也放进 compose，可以显式启用 `web` profile：

```bash
docker compose --profile web up -d web
```

## Go 本地开发

```bash
go test ./...
go run ./cmd/server
```

依赖本地 PostgreSQL 和 Redis，默认配置见 `.env.example` 或 `configs/config.yaml.example`。

## 前端服务开发

```bash
cd web
npm install
npm run dev
```

默认通过 `VITE_API_BASE_URL=http://localhost:8080/api/v1` 访问后端。

## Mock 验收

```bash
curl -s -X POST http://localhost:8080/api/v1/mock/accounts \
  -H 'Content-Type: application/json' \
  -d '{"tenant_id":"00000000-0000-0000-0000-000000000001","provider":"douyin","account_name":"测试抖音号"}'
```

拿到 `account_id` 后：

```bash
curl -X POST http://localhost:8080/api/v1/accounts/{account_id}/sync-posts
curl -X POST http://localhost:8080/api/v1/accounts/{account_id}/sync-comments
curl http://localhost:8080/api/v1/reply-tasks
```

批准低风险公开评论回复：

```bash
curl -X POST http://localhost:8080/api/v1/reply-tasks/{reply_task_id}/approve
```

模拟用户主动私信：

```bash
curl -s -X POST http://localhost:8080/api/v1/mock/direct-messages \
  -H 'Content-Type: application/json' \
  -d '{"account_id":"{account_id}","external_user_id":"mock_user_price","user_nickname":"小丸子","content":"价格"}'
```

如果本地没有可用 LLM，私信 worker 会走规则 fallback，不阻塞闭环。

## 关键约束

- 评论后只允许公开评论回复，引导用户主动私信。
- 不实现“用户只评论后系统主动私信用户”的链路。
- 评论公开回复默认不自动发送，`AUTO_SEND_COMMENT_REPLY=false`。
- 私信自动回复必须经过 policy 检查。
- 投诉、退款、举报、人工、客服等关键词直接转人工。

更多接口见 [docs/api.md](docs/api.md)。
