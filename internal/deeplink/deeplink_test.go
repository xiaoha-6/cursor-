package deeplink

import (
	"net/url"
	"testing"

	serverconfig "cursor/internal/backend/server/config"
)

func TestParseOpenAIImportFromWebsite(t *testing.T) {
	raw := "xiaohacursor://v1/import?" + url.Values{
		"name":           {"小哈AI"},
		"endpoint":       {"https://api.xiaohaweb.com/v1"},
		"apiKey":         {"sk-test"},
		"type":           {"openai"},
		"model":          {"gpt-5.5"},
		"tooltip":        {"小哈AI · GPT"},
		"openAIEndpoint": {"/v1/chat/completions"},
	}.Encode()

	payload, err := Parse(raw)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if payload.DisplayName != "小哈AI" {
		t.Fatalf("DisplayName = %q", payload.DisplayName)
	}
	if payload.Type != "openai" {
		t.Fatalf("Type = %q", payload.Type)
	}
	if payload.BaseURL != "https://api.xiaohaweb.com/v1" {
		t.Fatalf("BaseURL = %q", payload.BaseURL)
	}
	if payload.APIKey != "sk-test" {
		t.Fatalf("APIKey = %q", payload.APIKey)
	}
	if payload.ModelID != "gpt-5.5" {
		t.Fatalf("ModelID = %q", payload.ModelID)
	}
	if payload.OpenAIEndpoint != "/v1/chat/completions" {
		t.Fatalf("OpenAIEndpoint = %q", payload.OpenAIEndpoint)
	}
}

func TestParseAnthropicStripsDefaults(t *testing.T) {
	raw := "xiaohacursor://v1/import?name=%E5%B0%8F%E5%93%88AI&endpoint=https://api.xiaohaweb.com&apiKey=sk-test&type=anthropic&model=claude-sonnet-4&tooltip=Claude"
	payload, err := Parse(raw)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if payload.Type != "anthropic" {
		t.Fatalf("Type = %q", payload.Type)
	}
	if payload.OpenAIEndpoint != "" {
		t.Fatalf("OpenAIEndpoint should be empty for anthropic, got %q", payload.OpenAIEndpoint)
	}
}

func TestParseQuotedWindowsArgAndDefaultEndpoint(t *testing.T) {
	raw := `"xiaohacursor://v1/import?endpoint=https://api.xiaohaweb.com/v1&apiKey=sk-test&model=gpt-5.5&type=openai"`
	payload, err := Parse(raw)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if payload.DisplayName != DefaultDisplayName {
		t.Fatalf("DisplayName = %q", payload.DisplayName)
	}
	if payload.OpenAIEndpoint != DefaultOpenAIEndpoint {
		t.Fatalf("OpenAIEndpoint = %q, want default chat completions", payload.OpenAIEndpoint)
	}
}

func TestApplyImportUpsertsByNameAndType(t *testing.T) {
	existing := serverconfig.DefaultConfig()
	existing.ModelAdapters = []serverconfig.ModelAdapterConfig{{
		DisplayName:    "小哈AI",
		Type:           "openai",
		BaseURL:        "https://old.example.com/v1",
		APIKey:         "old-key",
		TooltipData:    "旧配置",
		ModelID:        "old-model",
		OpenAIEndpoint: "/v1/responses",
	}}

	payload, err := Parse("xiaohacursor://v1/import?name=小哈AI&endpoint=https://api.xiaohaweb.com/v1&apiKey=sk-new&type=openai&model=gpt-5.5&tooltip=新导入&openAIEndpoint=/v1/chat/completions")
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	next, updated, err := ApplyImport(existing, payload)
	if err != nil {
		t.Fatalf("ApplyImport() error = %v", err)
	}
	if !updated {
		t.Fatal("expected existing adapter to be updated")
	}
	if len(next.ModelAdapters) != 1 {
		t.Fatalf("len(adapters) = %d, want 1", len(next.ModelAdapters))
	}
	got := next.ModelAdapters[0]
	if got.APIKey != "sk-new" {
		t.Fatalf("APIKey = %q", got.APIKey)
	}
	if got.BaseURL != "https://api.xiaohaweb.com/v1" {
		t.Fatalf("BaseURL = %q", got.BaseURL)
	}
	if got.ModelID != "gpt-5.5" {
		t.Fatalf("ModelID = %q", got.ModelID)
	}
	if got.OpenAIEndpoint != "/v1/chat/completions" {
		t.Fatalf("OpenAIEndpoint = %q", got.OpenAIEndpoint)
	}
}

func TestApplyImportAddsAnthropicBesideOpenAI(t *testing.T) {
	existing := serverconfig.DefaultConfig()
	existing.ModelAdapters = []serverconfig.ModelAdapterConfig{{
		DisplayName:    "小哈AI · Plus 号池",
		Type:           "openai",
		BaseURL:        "https://api.xiaohaweb.com/v1",
		APIKey:         "sk-gpt",
		TooltipData:    "GPT",
		ModelID:        "gpt-5.5",
		OpenAIEndpoint: "/v1/chat/completions",
	}}
	payload, err := Parse("xiaohacursor://v1/import?name=小哈AI · Claude&endpoint=https://api.xiaohaweb.com&apiKey=sk-claude&type=anthropic&model=claude-sonnet-4-6&tooltip=Claude")
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	next, updated, err := ApplyImport(existing, payload)
	if err != nil {
		t.Fatalf("ApplyImport() error = %v", err)
	}
	if updated {
		t.Fatal("anthropic import should add a new adapter")
	}
	if len(next.ModelAdapters) != 2 {
		t.Fatalf("len(adapters) = %d, want 2", len(next.ModelAdapters))
	}
}

func TestApplyImportConvertsSameNameAnthropicToOpenAI(t *testing.T) {
	existing := serverconfig.DefaultConfig()
	existing.ModelAdapters = []serverconfig.ModelAdapterConfig{{
		DisplayName:             "小哈 AI · Claude 真实官方 CC Max 号池中转",
		Type:                    "anthropic",
		BaseURL:                 "https://api.xiaohaweb.com",
		APIKey:                  "sk-claude",
		TooltipData:             "Claude",
		ModelID:                 "claude-sonnet-4",
		AnthropicThinkingEffort: "xhigh",
	}}
	payload, err := Parse("xiaohacursor://v1/import?name=小哈 AI · Claude 真实官方 CC Max 号池中转&endpoint=https://api.xiaohaweb.com/v1&apiKey=sk-claude&type=openai&model=claude-sonnet-4-6&tooltip=Claude&openAIEndpoint=/v1/chat/completions")
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	next, updated, err := ApplyImport(existing, payload)
	if err != nil {
		t.Fatalf("ApplyImport() error = %v", err)
	}
	if !updated {
		t.Fatal("expected existing Claude adapter to be updated")
	}
	if len(next.ModelAdapters) != 1 {
		t.Fatalf("len(adapters) = %d, want 1", len(next.ModelAdapters))
	}
	got := next.ModelAdapters[0]
	if got.Type != "openai" {
		t.Fatalf("Type = %q", got.Type)
	}
	if got.ModelID != "claude-sonnet-4-6" {
		t.Fatalf("ModelID = %q", got.ModelID)
	}
	if got.OpenAIEndpoint != "/v1/chat/completions" {
		t.Fatalf("OpenAIEndpoint = %q", got.OpenAIEndpoint)
	}
}

func TestLooksLikeAndExtractFromArgs(t *testing.T) {
	if !LooksLike("xiaohacursor://v1/import?apiKey=1") {
		t.Fatal("expected LooksLike to accept scheme")
	}
	got := ExtractFromArgs([]string{"/Applications/Cursor助手.app/Contents/MacOS/Cursor助手", `xiaohacursor://v1/import?apiKey=1&endpoint=https://api.example.com&model=gpt`})
	if len(got) != 1 {
		t.Fatalf("ExtractFromArgs = %#v", got)
	}
}
