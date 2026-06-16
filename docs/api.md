# API

Base URL: `http://localhost:8080/api/v1`

## Health

`GET /healthz`

## Mock 闭环

1. `POST /api/v1/mock/accounts`
2. `POST /api/v1/accounts/:account_id/sync-posts`
3. `POST /api/v1/accounts/:account_id/sync-comments`
4. `GET /api/v1/reply-tasks`
5. `POST /api/v1/reply-tasks/:id/approve`
6. `POST /api/v1/mock/direct-messages`
7. `GET /api/v1/direct-message-sessions`
8. `GET /api/v1/direct-message-sessions/:session_id/messages`

## Accounts

`GET /api/v1/accounts`

`POST /api/v1/mock/accounts`

```json
{
  "tenant_id": "00000000-0000-0000-0000-000000000001",
  "provider": "douyin",
  "account_name": "测试抖音号"
}
```

## Comments

`POST /api/v1/accounts/:account_id/sync-posts`

`POST /api/v1/accounts/:account_id/sync-comments`

`GET /api/v1/comments?account_id=&status=&intent=`

`GET /api/v1/reply-tasks?account_id=&status=`

`GET /api/v1/reply-rules?tenant_id=&provider=&intent=&enabled=`

`POST /api/v1/reply-rules`

```json
{
  "tenant_id": "00000000-0000-0000-0000-000000000001",
  "name": "价格咨询",
  "provider": "douyin",
  "keywords": "价格，多少钱，费用",
  "intent": "price",
  "reply_template": "可以的，私信我回复「价格」，我把详细信息发你～",
  "priority": 10,
  "enabled": true
}
```

`PUT /api/v1/reply-rules/:id`

`POST /api/v1/reply-rules/:id/enable`

`POST /api/v1/reply-rules/:id/disable`

`POST /api/v1/reply-tasks/:id/approve`

`POST /api/v1/reply-tasks/:id/skip`

## Leads

`GET /api/v1/leads?account_id=&status=`

## Direct Messages

`POST /api/v1/webhooks/douyin`

`POST /api/v1/mock/direct-messages`

```json
{
  "account_id": "uuid",
  "external_user_id": "mock_user_price",
  "user_nickname": "小丸子",
  "content": "价格"
}
```

`GET /api/v1/direct-message-sessions`

`GET /api/v1/direct-message-sessions/:session_id/messages`

`GET /api/v1/direct-message-reply-tasks`

`POST /api/v1/direct-message-sessions/:session_id/handoff`

`POST /api/v1/direct-message-sessions/:session_id/enable-bot`
