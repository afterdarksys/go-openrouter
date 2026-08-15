package openrouter

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	BaseURL        = "https://openrouter.ai/api/v1"
	DefaultModel   = "anthropic/claude-3.5-sonnet"
	DefaultTimeout = 60 * time.Second
)

type Client struct {
	APIKey     string
	HTTPClient *http.Client
	BaseURL    string
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	Temperature float64   `json:"temperature,omitempty"`
	MaxTokens   int       `json:"max_tokens,omitempty"`
	Stream      bool      `json:"stream,omitempty"`
}

type ChatResponse struct {
	ID      string `json:"id"`
	Model   string `json:"model"`
	Choices []struct {
		Message      Message `json:"message"`
		FinishReason string  `json:"finish_reason"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
}

type Model struct {
	ID               string            `json:"id"`
	Name             string            `json:"name"`
	Description      string            `json:"description"`
	CanonicalSlug    string            `json:"canonical_slug"`
	ContextLength    int               `json:"context_length"`
	SupportedParams  []string          `json:"supported_parameters"`
	KnowledgeCutoff  string            `json:"knowledge_cutoff"`
	Architecture     ModelArchitecture `json:"architecture"`
	Pricing          ModelPricing      `json:"pricing"`
	TopProvider      TopProvider       `json:"top_provider"`
	PerRequestLimits interface{}       `json:"per_request_limits"`
}

type ModelArchitecture struct {
	InputModalities  []string `json:"input_modalities"`
	OutputModalities []string `json:"output_modalities"`
	Modality         string   `json:"modality"`
	Tokenizer        string   `json:"tokenizer"`
	InstructType     string   `json:"instruct_type"`
}

type ModelPricing struct {
	Prompt     string `json:"prompt"`
	Completion string `json:"completion"`
	Image      string `json:"image"`
	Request    string `json:"request"`
}

type TopProvider struct {
	ContextLength       int  `json:"context_length"`
	MaxCompletionTokens int  `json:"max_completion_tokens"`
	IsModerated         bool `json:"is_moderated"`
}

type ModelsResponse struct {
	Data []Model `json:"data"`
}

type ModelFilters struct {
	Query               string
	Category            string
	SupportedParameters string
	OutputModalities    string
	InputModalities     string
	Sort                string
	Architecture        string
	Providers           string
	Region              string
	ZeroDataRetention   bool
	Context             int
	MinPrice            *float64
	MaxPrice            *float64
}

type CreditsResponse struct {
	Data Credits `json:"data"`
}

type Credits struct {
	TotalCredits float64 `json:"total_credits"`
	TotalUsage   float64 `json:"total_usage"`
}

type KeyResponse struct {
	Data APIKeyInfo `json:"data"`
}

type KeysResponse struct {
	Data []APIKeyInfo `json:"data"`
}

type APIKeyInfo struct {
	Hash              string  `json:"hash"`
	Name              string  `json:"name"`
	Label             string  `json:"label"`
	Disabled          bool    `json:"disabled"`
	Usage             float64 `json:"usage"`
	UsageDaily        float64 `json:"usage_daily"`
	UsageWeekly       float64 `json:"usage_weekly"`
	UsageMonthly      float64 `json:"usage_monthly"`
	BYOKUsage         float64 `json:"byok_usage"`
	BYOKUsageDaily    float64 `json:"byok_usage_daily"`
	BYOKUsageWeekly   float64 `json:"byok_usage_weekly"`
	BYOKUsageMonthly  float64 `json:"byok_usage_monthly"`
	Limit             float64 `json:"limit"`
	LimitRemaining    float64 `json:"limit_remaining"`
	LimitReset        string  `json:"limit_reset"`
	IsFreeTier        bool    `json:"is_free_tier"`
	IsManagementKey   bool    `json:"is_management_key"`
	IsProvisioningKey bool    `json:"is_provisioning_key"`
	CreatedAt         string  `json:"created_at"`
	UpdatedAt         string  `json:"updated_at"`
	ExpiresAt         string  `json:"expires_at"`
	WorkspaceID       string  `json:"workspace_id"`
}

type ActivityResponse struct {
	Data []ActivityItem `json:"data"`
}

type ActivityItem struct {
	Date               string  `json:"date"`
	Model              string  `json:"model"`
	ModelPermaslug     string  `json:"model_permaslug"`
	ProviderName       string  `json:"provider_name"`
	Requests           int     `json:"requests"`
	PromptTokens       int     `json:"prompt_tokens"`
	CompletionTokens   int     `json:"completion_tokens"`
	ReasoningTokens    int     `json:"reasoning_tokens"`
	Usage              float64 `json:"usage"`
	BYOKUsageInference float64 `json:"byok_usage_inference"`
	EndpointID         string  `json:"endpoint_id"`
}

type GenerationResponse struct {
	Data Generation `json:"data"`
}

type Generation struct {
	ID                     string  `json:"id"`
	CreatedAt              string  `json:"created_at"`
	Model                  string  `json:"model"`
	ProviderName           string  `json:"provider_name"`
	FinishReason           string  `json:"finish_reason"`
	NativeFinishReason     string  `json:"native_finish_reason"`
	TokensPrompt           int     `json:"tokens_prompt"`
	TokensCompletion       int     `json:"tokens_completion"`
	NativeTokensPrompt     int     `json:"native_tokens_prompt"`
	NativeTokensCompletion int     `json:"native_tokens_completion"`
	NativeTokensReasoning  int     `json:"native_tokens_reasoning"`
	TotalCost              float64 `json:"total_cost"`
	Usage                  float64 `json:"usage"`
	Latency                int     `json:"latency"`
	GenerationTime         int     `json:"generation_time"`
	IsBYOK                 bool    `json:"is_byok"`
	DataRegion             string  `json:"data_region"`
	Router                 string  `json:"router"`
	ServiceTier            string  `json:"service_tier"`
	RequestID              string  `json:"request_id"`
}

type apiErrorResponse struct {
	Error interface{} `json:"error"`
}

func NewClient(apiKey string) *Client {
	return &Client{
		APIKey: strings.TrimSpace(apiKey),
		HTTPClient: &http.Client{
			Timeout: DefaultTimeout,
		},
		BaseURL: BaseURL,
	}
}

func (c *Client) Chat(ctx context.Context, messages []Message, model string) (*ChatResponse, error) {
	if c.APIKey == "" {
		return nil, fmt.Errorf("API key not configured")
	}
	if model == "" {
		model = DefaultModel
	}

	reqBody := ChatRequest{
		Model:    model,
		Messages: messages,
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", c.BaseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("HTTP-Referer", "https://github.com/yourusername/go-openrouter-chatbot")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, c.apiError(resp)
	}

	var chatResp ChatResponse
	if err := json.NewDecoder(resp.Body).Decode(&chatResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &chatResp, nil
}

func (c *Client) ListModels(ctx context.Context) ([]Model, error) {
	return c.ListModelsFiltered(ctx, ModelFilters{})
}

func (c *Client) ListModelsFiltered(ctx context.Context, filters ModelFilters) ([]Model, error) {
	if c.APIKey == "" {
		return nil, fmt.Errorf("API key not configured")
	}

	query := url.Values{}
	if filters.Query != "" {
		query.Set("q", filters.Query)
	}
	if filters.Category != "" {
		query.Set("category", filters.Category)
	}
	if filters.SupportedParameters != "" {
		query.Set("supported_parameters", filters.SupportedParameters)
	}
	if filters.OutputModalities != "" {
		query.Set("output_modalities", filters.OutputModalities)
	}
	if filters.InputModalities != "" {
		query.Set("input_modalities", filters.InputModalities)
	}
	if filters.Sort != "" {
		query.Set("sort", filters.Sort)
	}
	if filters.Context > 0 {
		query.Set("context", fmt.Sprintf("%d", filters.Context))
	}
	if filters.MinPrice != nil {
		query.Set("min_price", fmt.Sprintf("%g", *filters.MinPrice))
	}
	if filters.MaxPrice != nil {
		query.Set("max_price", fmt.Sprintf("%g", *filters.MaxPrice))
	}
	if filters.Architecture != "" {
		query.Set("arch", filters.Architecture)
	}
	if filters.Providers != "" {
		query.Set("providers", filters.Providers)
	}
	if filters.ZeroDataRetention {
		query.Set("zdr", "true")
	}
	if filters.Region != "" {
		query.Set("region", filters.Region)
	}

	var modelsResp ModelsResponse
	if err := c.getJSON(ctx, "/models", query, &modelsResp); err != nil {
		return nil, err
	}

	return modelsResp.Data, nil
}

func (c *Client) GetCredits(ctx context.Context) (*Credits, error) {
	var creditsResp CreditsResponse
	if err := c.getJSON(ctx, "/credits", nil, &creditsResp); err != nil {
		return nil, err
	}
	return &creditsResp.Data, nil
}

func (c *Client) GetCurrentKey(ctx context.Context) (*APIKeyInfo, error) {
	var keyResp KeyResponse
	if err := c.getJSON(ctx, "/key", nil, &keyResp); err != nil {
		return nil, err
	}
	return &keyResp.Data, nil
}

func (c *Client) ListKeys(ctx context.Context, includeDisabled bool) ([]APIKeyInfo, error) {
	query := url.Values{}
	if includeDisabled {
		query.Set("include_disabled", "true")
	}

	var keysResp KeysResponse
	if err := c.getJSON(ctx, "/keys", query, &keysResp); err != nil {
		return nil, err
	}
	return keysResp.Data, nil
}

func (c *Client) GetActivity(ctx context.Context, date, apiKeyHash string) ([]ActivityItem, error) {
	query := url.Values{}
	if date != "" {
		query.Set("date", date)
	}
	if apiKeyHash != "" {
		query.Set("api_key_hash", apiKeyHash)
	}

	var activityResp ActivityResponse
	if err := c.getJSON(ctx, "/activity", query, &activityResp); err != nil {
		return nil, err
	}
	return activityResp.Data, nil
}

func (c *Client) GetGeneration(ctx context.Context, id string) (*Generation, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, fmt.Errorf("generation id is required")
	}

	query := url.Values{}
	query.Set("id", id)

	var generationResp GenerationResponse
	if err := c.getJSON(ctx, "/generation", query, &generationResp); err != nil {
		return nil, err
	}
	return &generationResp.Data, nil
}

func (c *Client) ValidateKey(ctx context.Context) error {
	if c.APIKey == "" {
		return fmt.Errorf("API key not configured")
	}

	req, err := http.NewRequestWithContext(ctx, "GET", c.BaseURL+"/key", nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.APIKey)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, resp.Body)
		return fmt.Errorf("invalid API key")
	}

	return nil
}

func (c *Client) getJSON(ctx context.Context, path string, query url.Values, out interface{}) error {
	if c.APIKey == "" {
		return fmt.Errorf("API key not configured")
	}

	requestURL := c.BaseURL + path
	if len(query) > 0 {
		requestURL += "?" + query.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, "GET", requestURL, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.APIKey)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return c.apiError(resp)
	}

	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("failed to decode response: %w", err)
	}
	return nil
}

func (c *Client) apiError(resp *http.Response) error {
	defer io.Copy(io.Discard, resp.Body)

	body, err := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if err != nil {
		return fmt.Errorf("API error (status %d)", resp.StatusCode)
	}

	message := parseAPIErrorMessage(body)
	if message == "" {
		message = http.StatusText(resp.StatusCode)
	}
	if message == "" {
		return fmt.Errorf("API error (status %d)", resp.StatusCode)
	}

	return fmt.Errorf("API error (status %d): %s", resp.StatusCode, sanitizeAPIError(message, c.APIKey))
}

func parseAPIErrorMessage(body []byte) string {
	var payload apiErrorResponse
	if err := json.Unmarshal(body, &payload); err != nil {
		return ""
	}

	switch errValue := payload.Error.(type) {
	case string:
		return errValue
	case map[string]interface{}:
		if message, ok := errValue["message"].(string); ok {
			return message
		}
		if code, ok := errValue["code"].(string); ok {
			return code
		}
	}

	return ""
}

func sanitizeAPIError(message, apiKey string) string {
	message = strings.TrimSpace(message)
	if apiKey != "" {
		message = strings.ReplaceAll(message, apiKey, "[redacted]")
	}
	return message
}
