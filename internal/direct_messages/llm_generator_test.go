package direct_messages

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestLLMReplyGeneratorGenerate(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chat/completions" {
			t.Fatalf("path = %s, want /chat/completions", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer test-key" {
			t.Fatalf("Authorization = %q", r.Header.Get("Authorization"))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"可以的，你想先了解哪一类价格？"}}]}`))
	}))
	defer server.Close()

	generator := NewLLMReplyGenerator(LLMReplyGeneratorConfig{
		BaseURL: server.URL,
		APIKey:  "test-key",
		Model:   "mock-model",
		Timeout: time.Second,
	})
	result, err := generator.Generate(context.Background(), GenerateDirectMessageReplyRequest{
		Provider:    "douyin",
		UserMessage: "价格",
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.GeneratedBy != GeneratedByLLM {
		t.Fatalf("GeneratedBy = %s, want %s", result.GeneratedBy, GeneratedByLLM)
	}
	if !strings.Contains(result.ReplyText, "价格") {
		t.Fatalf("ReplyText = %q, want price reply", result.ReplyText)
	}
}

func TestLLMReplyGeneratorEmptyReply(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":" "}}]}`))
	}))
	defer server.Close()

	generator := NewLLMReplyGenerator(LLMReplyGeneratorConfig{
		BaseURL: server.URL,
		Model:   "mock-model",
		Timeout: time.Second,
	})
	_, err := generator.Generate(context.Background(), GenerateDirectMessageReplyRequest{
		UserMessage: "价格",
	})
	if err == nil {
		t.Fatal("expected empty reply error")
	}
}

func TestLLMReplyGeneratorTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(50 * time.Millisecond)
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"太晚了"}}]}`))
	}))
	defer server.Close()

	generator := NewLLMReplyGenerator(LLMReplyGeneratorConfig{
		BaseURL: server.URL,
		Model:   "mock-model",
		Timeout: 10 * time.Millisecond,
	})
	_, err := generator.Generate(context.Background(), GenerateDirectMessageReplyRequest{
		UserMessage: "价格",
	})
	if err == nil {
		t.Fatal("expected timeout error")
	}
}
