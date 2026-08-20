package deeplink

import (
	"errors"
	"fmt"
	"net/url"
	"strings"

	serverconfig "cursor/internal/backend/server/config"
	"cursor/internal/modelchannel"
)

const (
	Scheme        = "xiaohacursor"
	ImportVersion = "v1"
	ImportPath    = "import"

	DefaultDisplayName    = "小哈AI"
	DefaultOpenAIEndpoint = modelchannel.OpenAIEndpointChatCompletions
)

var (
	ErrNotDeeplink  = errors.New("不是小哈 Cursor 助手导入链接")
	ErrBadPath      = errors.New("导入链接路径无效，期望 xiaohacursor://v1/import")
	ErrMissingKey   = errors.New("导入链接缺少 apiKey")
	ErrMissingURL   = errors.New("导入链接缺少 endpoint")
	ErrMissingModel = errors.New("导入链接缺少 model")
)

type ImportPayload struct {
	DisplayName    string
	Type           string
	BaseURL        string
	APIKey         string
	ModelID        string
	Tooltip        string
	OpenAIEndpoint string
}

type ImportedEvent struct {
	DisplayName string `json:"displayName"`
	Updated     bool   `json:"updated"`
}

func Normalize(raw string) string {
	return strings.TrimSpace(strings.Trim(strings.TrimSpace(raw), `"'`))
}

func LooksLike(raw string) bool {
	return strings.HasPrefix(strings.ToLower(Normalize(raw)), Scheme+":")
}

func ExtractFromArgs(args []string) []string {
	if len(args) == 0 {
		return nil
	}
	found := make([]string, 0, 1)
	start := 0
	if len(args) > 0 && !LooksLike(args[0]) {
		start = 1
	}
	for _, arg := range args[start:] {
		if LooksLike(arg) {
			found = append(found, Normalize(arg))
		}
	}
	return found
}

func Parse(raw string) (ImportPayload, error) {
	normalized := Normalize(raw)
	if !LooksLike(normalized) {
		return ImportPayload{}, ErrNotDeeplink
	}
	parsed, err := url.Parse(normalized)
	if err != nil {
		return ImportPayload{}, fmt.Errorf("解析导入链接失败: %w", err)
	}
	if !strings.EqualFold(parsed.Scheme, Scheme) {
		return ImportPayload{}, ErrNotDeeplink
	}
	if !isImportPath(parsed) {
		return ImportPayload{}, ErrBadPath
	}

	query := parsed.Query()
	adapterType := strings.ToLower(strings.TrimSpace(firstQueryValue(query, "type")))
	if adapterType == "" {
		adapterType = "openai"
	}
	if adapterType != "openai" && adapterType != "anthropic" {
		return ImportPayload{}, errors.New("导入链接 type 仅支持 openai 或 anthropic")
	}

	payload := ImportPayload{
		DisplayName:    firstNonEmpty(firstQueryValue(query, "name"), DefaultDisplayName),
		Type:           adapterType,
		BaseURL:        strings.TrimSpace(firstQueryValue(query, "endpoint", "baseURL", "baseUrl")),
		APIKey:         strings.TrimSpace(firstQueryValue(query, "apiKey", "apikey", "key")),
		ModelID:        strings.TrimSpace(firstQueryValue(query, "model", "modelID", "modelId")),
		Tooltip:        strings.TrimSpace(firstQueryValue(query, "tooltip", "tooltipData")),
		OpenAIEndpoint: strings.TrimSpace(firstQueryValue(query, "openAIEndpoint", "openaiEndpoint")),
	}
	if payload.BaseURL == "" {
		return ImportPayload{}, ErrMissingURL
	}
	if payload.APIKey == "" {
		return ImportPayload{}, ErrMissingKey
	}
	if payload.ModelID == "" {
		return ImportPayload{}, ErrMissingModel
	}
	if payload.Tooltip == "" {
		payload.Tooltip = payload.DisplayName + " 一键导入"
	}
	if payload.Type == "openai" && payload.OpenAIEndpoint == "" {
		payload.OpenAIEndpoint = DefaultOpenAIEndpoint
	}
	if payload.Type != "openai" {
		payload.OpenAIEndpoint = ""
	}
	return payload, nil
}

func (payload ImportPayload) ToAdapter() serverconfig.ModelAdapterConfig {
	adapter := serverconfig.ModelAdapterConfig{
		DisplayName:             payload.DisplayName,
		Type:                    payload.Type,
		BaseURL:                 payload.BaseURL,
		APIKey:                  payload.APIKey,
		TooltipData:             payload.Tooltip,
		ModelID:                 payload.ModelID,
		OpenAIEndpoint:          payload.OpenAIEndpoint,
		AnthropicThinkingEffort: "xhigh",
	}
	return adapter
}

func ApplyImport(cfg serverconfig.Config, payload ImportPayload) (serverconfig.Config, bool, error) {
	incoming := payload.ToAdapter()
	adapters := append([]serverconfig.ModelAdapterConfig(nil), cfg.ModelAdapters...)
	index := findMatchingAdapter(adapters, incoming)
	updated := index >= 0
	if updated {
		adapters[index] = mergeAdapter(adapters[index], incoming)
	} else {
		adapters = append(adapters, incoming)
	}
	cfg.ModelAdapters = adapters
	normalized, err := serverconfig.NormalizeConfig(cfg)
	if err != nil {
		return serverconfig.Config{}, false, err
	}
	return normalized, updated, nil
}

func mergeAdapter(existing, incoming serverconfig.ModelAdapterConfig) serverconfig.ModelAdapterConfig {
	next := existing
	next.DisplayName = incoming.DisplayName
	next.Type = incoming.Type
	next.BaseURL = incoming.BaseURL
	next.APIKey = incoming.APIKey
	next.TooltipData = incoming.TooltipData
	next.ModelID = incoming.ModelID
	if incoming.Type == "openai" {
		next.OpenAIEndpoint = incoming.OpenAIEndpoint
		next.AnthropicThinkingEffort = ""
		next.AnthropicExtraParamsEnabled = false
		next.AnthropicExtraParamsJSON = ""
	} else {
		next.OpenAIEndpoint = ""
		next.OpenAIExtraParamsEnabled = false
		next.OpenAIExtraParamsJSON = ""
		if strings.TrimSpace(next.AnthropicThinkingEffort) == "" {
			next.AnthropicThinkingEffort = "xhigh"
		}
	}
	return next
}

func findMatchingAdapter(adapters []serverconfig.ModelAdapterConfig, incoming serverconfig.ModelAdapterConfig) int {
	incomingName := strings.TrimSpace(incoming.DisplayName)
	incomingType := strings.ToLower(strings.TrimSpace(incoming.Type))
	incomingBaseURL, _ := modelchannel.NormalizeBaseURL(incoming.BaseURL)
	incomingKey := strings.TrimSpace(incoming.APIKey)

	for index, item := range adapters {
		if strings.TrimSpace(item.DisplayName) == incomingName && strings.ToLower(strings.TrimSpace(item.Type)) == incomingType {
			return index
		}
	}
	if incomingBaseURL == "" || incomingKey == "" {
		return -1
	}
	for index, item := range adapters {
		itemURL, err := modelchannel.NormalizeBaseURL(item.BaseURL)
		if err != nil {
			continue
		}
		if strings.ToLower(strings.TrimSpace(item.Type)) == incomingType && itemURL == incomingBaseURL && strings.TrimSpace(item.APIKey) == incomingKey {
			return index
		}
	}
	return -1
}

func isImportPath(parsed *url.URL) bool {
	host := strings.Trim(strings.ToLower(parsed.Host), "/")
	path := strings.Trim(strings.ToLower(parsed.Path), "/")
	combined := strings.Trim(host+"/"+path, "/")
	return combined == ImportVersion+"/"+ImportPath || path == ImportVersion+"/"+ImportPath
}

func firstQueryValue(query url.Values, keys ...string) string {
	for _, key := range keys {
		if value := strings.TrimSpace(query.Get(key)); value != "" {
			return value
		}
	}
	return ""
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}
