# 小红书 Provider

第一版仅提供 `xiaohongshu.MockProvider` 占位，用于保持 provider registry 和后续扩展接口一致。

## 当前行为

- OAuth 和 token mock 可返回测试值。
- 作品和评论列表返回空集合。
- 评论回复和私信发送返回明确的未实现错误。

## 后续接入

后续如果接入真实平台能力，需要继续遵守第一版边界：

- 不做非官方抓包。
- 不使用个人 cookie 模拟登录。
- 不绕过平台限制发私信。
- 不监听未授权账号评论。
