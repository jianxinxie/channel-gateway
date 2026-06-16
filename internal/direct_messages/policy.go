package direct_messages

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

type ReplyPolicyResult struct {
	Allowed       bool
	ManualNeeded  bool
	RiskLevel     string
	FailureReason string
}

var forbiddenDMReplyFragments = []string{
	"http://",
	"https://",
	"加微信",
	"微信号",
	"vx",
	"二维码",
	"赌博",
	"贷款",
	"刷单",
	"返现",
}

var handoffKeywords = []string{
	"人工",
	"客服",
	"真人",
	"电话",
	"联系",
	"投诉",
	"退款",
	"举报",
	"骗子",
	"违法",
	"差评",
	"垃圾",
}

func CheckDirectMessageReply(replyText string) ReplyPolicyResult {
	replyText = strings.TrimSpace(replyText)
	if replyText == "" {
		return ReplyPolicyResult{
			Allowed:       false,
			ManualNeeded:  true,
			RiskLevel:     RiskLevelMedium,
			FailureReason: "回复不能为空",
		}
	}
	if utf8.RuneCountInString(replyText) > 300 {
		return ReplyPolicyResult{
			Allowed:       false,
			ManualNeeded:  true,
			RiskLevel:     RiskLevelMedium,
			FailureReason: "回复长度超过 300 个字符",
		}
	}
	lower := strings.ToLower(replyText)
	for _, fragment := range forbiddenDMReplyFragments {
		if strings.Contains(lower, strings.ToLower(fragment)) {
			return ReplyPolicyResult{
				Allowed:       false,
				ManualNeeded:  true,
				RiskLevel:     RiskLevelHigh,
				FailureReason: fmt.Sprintf("回复包含禁用内容: %s", fragment),
			}
		}
	}
	return ReplyPolicyResult{Allowed: true, RiskLevel: RiskLevelLow}
}

func ShouldHandoffUserMessage(userMessage string, botTurnCount int) (bool, string) {
	if botTurnCount >= 5 {
		return true, "bot 连续回复超过 5 轮，需要人工接管"
	}
	trimmed := strings.TrimSpace(userMessage)
	lower := strings.ToLower(trimmed)
	for _, keyword := range handoffKeywords {
		if strings.Contains(trimmed, keyword) || strings.Contains(lower, strings.ToLower(keyword)) {
			return true, "用户消息命中人工接管关键词: " + keyword
		}
	}
	return false, ""
}
