package agent

import (
	"context"
	"strings"
	"testing"

	"github.com/lucasnevespereira/nevinho/config"
	"github.com/lucasnevespereira/nevinho/llm"
)

func TestHasDevanagariProse(t *testing.T) {
	tests := []struct {
		name string
		text string
		want bool
	}{
		{"Roman Hinglish", "Pyaar ka matlab love and care hai.", false},
		{"English", "A variable stores a value.", false},
		{"Devanagari prose", "प्यार ka matlab love hai.", true},
		{"Inline code", "Use `नमस्ते` as an example.", false},
		{"Fenced code", "Example:\n```text\nनमस्ते\n```\nDone.", false},
		{"Devanagari after code", "```text\nhello\n```\nअब बताओ", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := hasDevanagariProse(tt.text); got != tt.want {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}

type languageRetryProvider struct {
	calls      int
	prompts    []string
	toolCounts []int
}

func (p *languageRetryProvider) Model() string {
	return "fake"
}

func (p *languageRetryProvider) Complete(_ context.Context, req *llm.Request) (*llm.Response, error) {
	p.calls++
	p.prompts = append(p.prompts, req.SystemPrompt)
	p.toolCounts = append(p.toolCounts, len(req.Tools))

	text := "यह जवाब हिंदी में है"
	if p.calls == 2 {
		text = "Yeh answer Roman Hinglish mein hai."
	}

	return &llm.Response{
		Text: text,
		Assistant: llm.Message{
			Role: llm.RoleAssistant,
			Text: text,
		},
		StopReason: llm.StopEndTurn,
	}, nil
}

func TestChatRetriesDevanagariInRomanScript(t *testing.T) {
	cfg, err := config.Load(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	provider := &languageRetryProvider{}
	a := New(provider, cfg, "test", "", ModeDaemon)

	turn, err := a.Chat("u", "Explain love", false, nil)
	if err != nil {
		t.Fatal(err)
	}

	if provider.calls != 2 {
		t.Fatalf("provider calls = %d, want 2", provider.calls)
	}
	if turn.Text != "Yeh answer Roman Hinglish mein hai." {
		t.Fatalf("reply = %q", turn.Text)
	}
	if hasDevanagariProse(turn.Text) {
		t.Fatal("final reply contains Devanagari")
	}
	if !strings.Contains(provider.prompts[1], "LANGUAGE CORRECTION") {
		t.Fatal("retry did not include language correction")
	}
	if provider.toolCounts[1] != 0 {
		t.Fatal("retry should have tools disabled")
	}

	history := a.messages("u")
	if len(history) != 2 || history[1].Text != turn.Text {
		t.Fatalf("rejected draft was saved in history: %+v", history)
	}
}
