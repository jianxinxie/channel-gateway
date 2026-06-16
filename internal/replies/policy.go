package replies

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

type PolicyResult struct {
	Allowed       bool
	ManualNeeded  bool
	RiskLevel     string
	FailureReason string
}

var forbiddenReplyFragments = []string{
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

func CheckCommentReply(replyText string, commentIntent string) PolicyResult {
	if commentIntent == "risk" {
		return PolicyResult{
			Allowed:       false,
			ManualNeeded:  true,
			RiskLevel:     RiskLevelHigh,
			FailureReason: "高风险评论需要人工处理",
		}
	}
	replyText = strings.TrimSpace(replyText)
	if replyText == "" {
		return PolicyResult{
			Allowed:       false,
			ManualNeeded:  true,
			RiskLevel:     RiskLevelMedium,
			FailureReason: "回复不能为空",
		}
	}
	if utf8.RuneCountInString(replyText) > 80 {
		return PolicyResult{
			Allowed:       false,
			ManualNeeded:  true,
			RiskLevel:     RiskLevelMedium,
			FailureReason: "回复长度超过 80 个字符",
		}
	}
	lower := strings.ToLower(replyText)
	for _, fragment := range forbiddenReplyFragments {
		if strings.Contains(lower, strings.ToLower(fragment)) {
			return PolicyResult{
				Allowed:       false,
				ManualNeeded:  true,
				RiskLevel:     RiskLevelHigh,
				FailureReason: fmt.Sprintf("回复包含禁用内容: %s", fragment),
			}
		}
	}
	return PolicyResult{Allowed: true, RiskLevel: RiskLevelLow}
}
