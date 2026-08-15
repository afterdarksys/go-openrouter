package openrouter

import (
	"context"
	"fmt"
)

// Skill represents an OpenRouter skill configuration
type Skill struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Prompt      string                 `json:"prompt"`
	Model       string                 `json:"model,omitempty"`
	Parameters  map[string]interface{} `json:"parameters,omitempty"`
}

// SkillExecutionRequest represents a request to execute a skill
type SkillExecutionRequest struct {
	SkillName string                 `json:"skill_name"`
	Input     string                 `json:"input"`
	Context   map[string]interface{} `json:"context,omitempty"`
}

// SkillExecutionResponse represents the response from executing a skill
type SkillExecutionResponse struct {
	Output     string                 `json:"output"`
	TokensUsed int                    `json:"tokens_used"`
	Model      string                 `json:"model"`
	Metadata   map[string]interface{} `json:"metadata,omitempty"`
}

// ExecuteSkill executes a skill using OpenRouter
func (c *Client) ExecuteSkill(ctx context.Context, skill *Skill, input string) (*SkillExecutionResponse, error) {
	model := skill.Model
	if model == "" {
		model = DefaultModel
	}

	// Build the prompt with skill context
	systemPrompt := skill.Prompt
	if skill.Description != "" {
		systemPrompt = fmt.Sprintf("%s\n\nDescription: %s", skill.Prompt, skill.Description)
	}

	messages := []Message{
		{
			Role:    "system",
			Content: systemPrompt,
		},
		{
			Role:    "user",
			Content: input,
		},
	}

	resp, err := c.Chat(ctx, messages, model)
	if err != nil {
		return nil, fmt.Errorf("failed to execute skill: %w", err)
	}

	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("no response from API")
	}

	return &SkillExecutionResponse{
		Output:     resp.Choices[0].Message.Content,
		TokensUsed: resp.Usage.TotalTokens,
		Model:      resp.Model,
		Metadata: map[string]interface{}{
			"finish_reason":     resp.Choices[0].FinishReason,
			"prompt_tokens":     resp.Usage.PromptTokens,
			"completion_tokens": resp.Usage.CompletionTokens,
		},
	}, nil
}

// ValidateSkill checks if a skill configuration is valid
func (c *Client) ValidateSkill(ctx context.Context, skill *Skill) error {
	if skill.Name == "" {
		return fmt.Errorf("skill name is required")
	}
	if skill.Prompt == "" {
		return fmt.Errorf("skill prompt is required")
	}

	// Test the skill with a simple input
	testResp, err := c.ExecuteSkill(ctx, skill, "test")
	if err != nil {
		return fmt.Errorf("skill validation failed: %w", err)
	}

	if testResp.Output == "" {
		return fmt.Errorf("skill produced empty output")
	}

	return nil
}
