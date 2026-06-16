package replies

import "testing"

func TestGenerateGuideReply(t *testing.T) {
	tests := []struct {
		intent  string
		keyword string
		reply   string
	}{
		{intent: "price", keyword: "价格", reply: "可以的，私信我回复「价格」，我把详细信息发你～"},
		{intent: "signup", keyword: "报名", reply: "收到啦，私信我回复「报名」，我发你完整流程～"},
		{intent: "resource", keyword: "资料", reply: "可以，私信我回复「资料」，我把资料发你～"},
		{intent: "purchase", keyword: "购买", reply: "可以了解，私信我回复「购买」，我发你详细方式～"},
	}

	for _, tt := range tests {
		t.Run(tt.intent, func(t *testing.T) {
			got := GenerateGuideReply(tt.intent)
			if got.Keyword != tt.keyword {
				t.Fatalf("keyword = %s, want %s", got.Keyword, tt.keyword)
			}
			if got.ReplyText != tt.reply {
				t.Fatalf("reply = %s, want %s", got.ReplyText, tt.reply)
			}
		})
	}
}
