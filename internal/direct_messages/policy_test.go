package direct_messages

import "testing"

func TestCheckDirectMessageReply(t *testing.T) {
	tests := []struct {
		name       string
		reply      string
		wantAllow  bool
		wantManual bool
	}{
		{name: "valid", reply: "可以的，你先说下想了解哪一类，我给你对应说明～", wantAllow: true},
		{name: "empty", reply: "  ", wantManual: true},
		{name: "url", reply: "详情看 https://example.com", wantManual: true},
		{name: "wechat", reply: "你可以加微信联系我", wantManual: true},
		{name: "too long", reply: repeatRune('好', 301), wantManual: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CheckDirectMessageReply(tt.reply)
			if got.Allowed != tt.wantAllow {
				t.Fatalf("Allowed = %v, want %v", got.Allowed, tt.wantAllow)
			}
			if got.ManualNeeded != tt.wantManual {
				t.Fatalf("ManualNeeded = %v, want %v", got.ManualNeeded, tt.wantManual)
			}
		})
	}
}

func TestShouldHandoffUserMessage(t *testing.T) {
	tests := []struct {
		name      string
		message   string
		turnCount int
		want      bool
	}{
		{name: "human requested", message: "我要人工客服", want: true},
		{name: "refund", message: "我要退款", want: true},
		{name: "too many bot turns", message: "还没解决", turnCount: 5, want: true},
		{name: "normal", message: "想了解价格", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, _ := ShouldHandoffUserMessage(tt.message, tt.turnCount)
			if got != tt.want {
				t.Fatalf("ShouldHandoffUserMessage() = %v, want %v", got, tt.want)
			}
		})
	}
}

func repeatRune(r rune, n int) string {
	buf := make([]rune, n)
	for i := range buf {
		buf[i] = r
	}
	return string(buf)
}
