package direct_messages

import (
	"context"
	"strings"
	"testing"
)

func TestRuleBasedFallbackGenerator(t *testing.T) {
	generator := NewRuleBasedFallbackGenerator()
	result, err := generator.Generate(context.Background(), GenerateDirectMessageReplyRequest{
		UserMessage: "价格",
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.GeneratedBy != GeneratedByFallback {
		t.Fatalf("GeneratedBy = %s, want %s", result.GeneratedBy, GeneratedByFallback)
	}
	if result.Intent != "price" {
		t.Fatalf("Intent = %s, want price", result.Intent)
	}
	if !strings.Contains(result.ReplyText, "价格") {
		t.Fatalf("ReplyText = %q, want price guidance", result.ReplyText)
	}
}
