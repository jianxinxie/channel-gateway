# 抖音 Provider

第一版默认使用 `douyin.MockProvider`，只验证授权、作品同步、评论同步、公开评论回复、私信 webhook 和私信发送链路。

## 已实现

- OAuth URL 生成。
- Mock token exchange / refresh。
- Mock 作品列表。
- Mock 评论列表。
- Mock 公开评论回复。
- Mock 私信 webhook 解析。
- Mock 私信发送。

## 第一版边界

- 不做非官方抓包。
- 不使用个人 cookie。
- 不监听未授权账号或竞品账号。
- 评论后只公开回复，引导用户主动私信。
- 用户主动私信后才允许 bot 自动回复。

## Mock 评论样例

- `多少钱？` -> `price`
- `怎么报名？` -> `signup`
- `有资料吗？` -> `resource`
- `怎么买？` -> `purchase`
- `这个是不是骗人的？` -> `risk`
