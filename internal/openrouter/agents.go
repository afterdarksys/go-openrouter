package openrouter

import (
	"context"
	"fmt"
	"time"
)

// Agent represents an OpenRouter agent configuration
type Agent struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Model       string                 `json:"model"`
	SystemPrompt string                `json:"system_prompt"`
	Tools       []AgentTool            `json:"tools,omitempty"`
	Memory      []Message              `json:"memory,omitempty"`
	Config      map[string]interface{} `json:"config,omitempty"`
}

// AgentTool represents a tool that an agent can use
type AgentTool struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Parameters  map[string]interface{} `json:"parameters,omitempty"`
	Handler     func(ctx context.Context, params map[string]interface{}) (interface{}, error) `json:"-"`
}

// AgentSession represents a conversation session with an agent
type AgentSession struct {
	ID        string    `json:"id"`
	AgentID   string    `json:"agent_id"`
	Messages  []Message `json:"messages"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// AgentResponse represents a response from an agent
type AgentResponse struct {
	Message     string                 `json:"message"`
	ToolCalls   []ToolCall             `json:"tool_calls,omitempty"`
	TokensUsed  int                    `json:"tokens_used"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

// ToolCall represents a call to a tool by the agent
type ToolCall struct {
	ToolName   string                 `json:"tool_name"`
	Parameters map[string]interface{} `json:"parameters"`
	Result     interface{}            `json:"result,omitempty"`
}

// CreateAgent creates a new agent configuration
func (c *Client) CreateAgent(agent *Agent) error {
	if agent.Name == "" {
		return fmt.Errorf("agent name is required")
	}
	if agent.Model == "" {
		agent.Model = DefaultModel
	}
	if agent.ID == "" {
		agent.ID = fmt.Sprintf("agent-%d", time.Now().Unix())
	}
	if agent.Memory == nil {
		agent.Memory = make([]Message, 0)
	}
	return nil
}

// Chat with an agent (maintains conversation context)
func (c *Client) AgentChat(ctx context.Context, agent *Agent, userMessage string) (*AgentResponse, error) {
	// Build messages with system prompt and memory
	messages := []Message{}

	if agent.SystemPrompt != "" {
		messages = append(messages, Message{
			Role:    "system",
			Content: agent.SystemPrompt,
		})
	}

	// Add memory (conversation history)
	messages = append(messages, agent.Memory...)

	// Add current user message
	messages = append(messages, Message{
		Role:    "user",
		Content: userMessage,
	})

	// Make the API call
	resp, err := c.Chat(ctx, messages, agent.Model)
	if err != nil {
		return nil, fmt.Errorf("agent chat failed: %w", err)
	}

	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("no response from agent")
	}

	assistantMessage := resp.Choices[0].Message.Content

	// Update agent memory
	agent.Memory = append(agent.Memory, Message{
		Role:    "user",
		Content: userMessage,
	})
	agent.Memory = append(agent.Memory, Message{
		Role:    "assistant",
		Content: assistantMessage,
	})

	return &AgentResponse{
		Message:    assistantMessage,
		TokensUsed: resp.Usage.TotalTokens,
		Metadata: map[string]interface{}{
			"model":             resp.Model,
			"finish_reason":     resp.Choices[0].FinishReason,
			"prompt_tokens":     resp.Usage.PromptTokens,
			"completion_tokens": resp.Usage.CompletionTokens,
		},
	}, nil
}

// ResetAgentMemory clears the agent's conversation history
func (c *Client) ResetAgentMemory(agent *Agent) {
	agent.Memory = make([]Message, 0)
}

// GetAgentMemory returns the agent's conversation history
func (c *Client) GetAgentMemory(agent *Agent) []Message {
	return agent.Memory
}

// SetAgentSystemPrompt updates the agent's system prompt
func (c *Client) SetAgentSystemPrompt(agent *Agent, prompt string) {
	agent.SystemPrompt = prompt
}
