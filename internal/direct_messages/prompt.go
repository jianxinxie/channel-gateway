package direct_messages

import (
	"fmt"
	"strings"
)

const SystemPrompt = `你是一个抖音账号的私信客服助手，负责在用户主动私信后进行自然、简短、合规的回复。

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
- 只输出最终要发送给用户的回复文本，不要解释`

func BuildUserPrompt(req GenerateDirectMessageReplyRequest) string {
	var builder strings.Builder
	builder.WriteString(fmt.Sprintf("平台：%s\n", valueOrDash(req.Provider)))
	builder.WriteString(fmt.Sprintf("用户昵称：%s\n", valueOrDash(req.UserNickname)))
	builder.WriteString(fmt.Sprintf("用户本次私信：%s\n\n", valueOrDash(req.UserMessage)))
	builder.WriteString(fmt.Sprintf("来源作品标题：%s\n", valueOrDash(req.SourcePostTitle)))
	builder.WriteString(fmt.Sprintf("来源评论：%s\n", valueOrDash(req.SourceCommentText)))
	builder.WriteString(fmt.Sprintf("线索意图：%s\n", valueOrDash(req.LeadIntent)))
	builder.WriteString(fmt.Sprintf("引导关键词：%s\n\n", valueOrDash(req.GuideKeyword)))
	builder.WriteString("最近对话：\n")
	if len(req.RecentMessages) == 0 {
		builder.WriteString("- 暂无\n")
	} else {
		for _, item := range req.RecentMessages {
			content := strings.TrimSpace(item.Content)
			if content == "" {
				continue
			}
			builder.WriteString(fmt.Sprintf("- %s/%s：%s\n", item.Direction, item.SenderType, content))
		}
	}
	builder.WriteString("\n业务目标：\n")
	builder.WriteString(valueOrDash(req.BusinessGoal))
	builder.WriteString("\n\n约束：\n")
	maxLength := req.Constraints.MaxLength
	if maxLength <= 0 {
		maxLength = 300
	}
	tone := req.Constraints.Tone
	if tone == "" {
		tone = "自然、简短、像真人客服"
	}
	builder.WriteString(fmt.Sprintf("- 最多 %d 个中文字符\n", maxLength))
	builder.WriteString(fmt.Sprintf("- 语气：%s\n", tone))
	builder.WriteString("- 不要发送链接\n")
	builder.WriteString("- 不要引导加微信\n")
	builder.WriteString("- 不要包含敏感词\n")
	builder.WriteString("- 像真人客服一样自然回复\n\n")
	builder.WriteString("请生成一条适合直接发送给用户的私信回复。\n")
	builder.WriteString("只输出回复文本，不要解释。")
	return builder.String()
}

func valueOrDash(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "-"
	}
	return value
}
