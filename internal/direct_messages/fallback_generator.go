package direct_messages

import (
	"context"
	"strings"
)

type RuleBasedFallbackGenerator struct{}

func NewRuleBasedFallbackGenerator() *RuleBasedFallbackGenerator {
	return &RuleBasedFallbackGenerator{}
}

func (g *RuleBasedFallbackGenerator) Generate(ctx context.Context, req GenerateDirectMessageReplyRequest) (*GenerateDirectMessageReplyResult, error) {
	content := req.UserMessage + " " + req.LeadIntent + " " + req.GuideKeyword
	reply := "收到啦，我先帮你记录一下。你可以简单说下你的需求，我再给你更准确的建议～"
	intent := "general"
	switch {
	case containsAny(content, "价格", "多少钱", "怎么收费", "费用", "price"):
		reply = "你好，价格会根据具体服务内容不同略有差异。你可以先告诉我你想了解哪一类，我给你发对应方案～"
		intent = "price"
	case containsAny(content, "报名", "预约", "体验", "怎么参加", "signup"):
		reply = "可以的，我先了解一下你的需求，然后发你报名流程。你是想咨询线上服务还是线下体验？"
		intent = "signup"
	case containsAny(content, "资料", "教程", "文档", "案例", "resource"):
		reply = "可以，我先发你一份基础介绍。你也可以告诉我你最想了解哪部分，我给你重点说明～"
		intent = "resource"
	case containsAny(content, "购买", "怎么买", "怎么购买", "链接", "地址", "purchase"):
		reply = "可以的，我先确认一下你的需求，再给你合适的购买方式和注意事项～"
		intent = "purchase"
	}
	return &GenerateDirectMessageReplyResult{
		ReplyText:   reply,
		Intent:      intent,
		RiskLevel:   RiskLevelLow,
		GeneratedBy: GeneratedByFallback,
	}, nil
}

func containsAny(content string, keywords ...string) bool {
	lower := strings.ToLower(content)
	for _, keyword := range keywords {
		if strings.Contains(content, keyword) || strings.Contains(lower, strings.ToLower(keyword)) {
			return true
		}
	}
	return false
}
