package comments

import "strings"

type IntentResult struct {
	Intent     string
	HighValue  bool
	Risk       bool
	LeadScore  int
	RiskReason string
}

var riskKeywords = []string{
	"投诉",
	"骗子",
	"骗人",
	"退款",
	"举报",
	"违法",
	"黑心",
	"差评",
	"垃圾",
}

var intentKeywords = map[string][]string{
	IntentPrice: {
		"价格",
		"多少钱",
		"怎么收费",
		"费用",
	},
	IntentSignup: {
		"报名",
		"预约",
		"体验",
		"怎么参加",
	},
	IntentResource: {
		"资料",
		"教程",
		"文档",
		"案例",
	},
	IntentPurchase: {
		"怎么买",
		"怎么购买",
		"链接",
		"地址",
	},
	IntentGeneral: {
		"课程",
		"私信",
		"详情",
		"咨询",
	},
}

func AnalyzeIntent(content string) IntentResult {
	normalized := strings.TrimSpace(content)
	lower := strings.ToLower(normalized)
	for _, keyword := range riskKeywords {
		if strings.Contains(normalized, keyword) || strings.Contains(lower, strings.ToLower(keyword)) {
			return IntentResult{
				Intent:     IntentRisk,
				HighValue:  false,
				Risk:       true,
				LeadScore:  0,
				RiskReason: keyword,
			}
		}
	}

	for intent, keywords := range intentKeywords {
		for _, keyword := range keywords {
			if strings.Contains(normalized, keyword) || strings.Contains(lower, strings.ToLower(keyword)) {
				score := 60
				if intent == IntentPrice || intent == IntentPurchase {
					score = 80
				}
				return IntentResult{
					Intent:    intent,
					HighValue: true,
					LeadScore: score,
				}
			}
		}
	}

	return IntentResult{Intent: IntentUnknown}
}
