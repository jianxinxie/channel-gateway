package comments

import "testing"

func TestAnalyzeIntent(t *testing.T) {
	tests := []struct {
		name      string
		content   string
		want      string
		highValue bool
		risk      bool
	}{
		{name: "price", content: "多少钱？", want: IntentPrice, highValue: true},
		{name: "signup", content: "怎么报名？", want: IntentSignup, highValue: true},
		{name: "resource", content: "有资料吗？", want: IntentResource, highValue: true},
		{name: "purchase", content: "怎么买？", want: IntentPurchase, highValue: true},
		{name: "risk", content: "这个是不是骗人的？", want: IntentRisk, risk: true},
		{name: "unknown", content: "路过看看", want: IntentUnknown},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := AnalyzeIntent(tt.content)
			if got.Intent != tt.want {
				t.Fatalf("intent = %s, want %s", got.Intent, tt.want)
			}
			if got.HighValue != tt.highValue {
				t.Fatalf("high value = %v, want %v", got.HighValue, tt.highValue)
			}
			if got.Risk != tt.risk {
				t.Fatalf("risk = %v, want %v", got.Risk, tt.risk)
			}
		})
	}
}
