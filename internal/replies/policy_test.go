package replies

import "testing"

func TestCheckCommentReply(t *testing.T) {
	t.Run("allows guide reply", func(t *testing.T) {
		result := CheckCommentReply("可以的，私信我回复「价格」，我把详细信息发你～", "price")
		if !result.Allowed {
			t.Fatalf("expected allowed, got %+v", result)
		}
	})

	t.Run("blocks url", func(t *testing.T) {
		result := CheckCommentReply("请看 https://example.com", "price")
		if result.Allowed || !result.ManualNeeded {
			t.Fatalf("expected manual required, got %+v", result)
		}
	})

	t.Run("risk intent requires manual", func(t *testing.T) {
		result := CheckCommentReply("高风险评论，请人工处理", "risk")
		if result.Allowed || result.RiskLevel != RiskLevelHigh {
			t.Fatalf("expected high risk manual required, got %+v", result)
		}
	})
}
