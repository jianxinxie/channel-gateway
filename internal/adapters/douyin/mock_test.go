package douyin

import (
	"context"
	"testing"

	"channel-gateway/internal/adapters"
)

func TestMockProviderListComments(t *testing.T) {
	provider := NewMockProvider()
	result, err := provider.ListComments(context.Background(), adapters.ListCommentsRequest{
		ExternalPostID: "mock_post_001",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Items) != 5 {
		t.Fatalf("items = %d, want 5", len(result.Items))
	}
	if result.Items[0].Content != "多少钱？" {
		t.Fatalf("first comment = %s", result.Items[0].Content)
	}
}
