package commands

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/yourusername/go-openrouter-chatbot/internal/config"
	"github.com/yourusername/go-openrouter-chatbot/internal/openrouter"
)

type DebugCommand struct {
	config *config.Config
	client *openrouter.Client
}

func NewDebugCommand(cfg *config.Config, client *openrouter.Client) *DebugCommand {
	return &DebugCommand{
		config: cfg,
		client: client,
	}
}

func (d *DebugCommand) Execute(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: /debug <skill-name>")
	}

	skillName := args[0]

	fmt.Printf("\n╔════════════════════════════════════════════════════════════╗\n")
	fmt.Printf("║            Debugging Skill: %-31s ║\n", skillName)
	fmt.Printf("╚════════════════════════════════════════════════════════════╝\n\n")

	// Check if skill exists in config
	skillPrompt, exists := d.config.Skills[skillName]
	if !exists {
		fmt.Printf("⚠ Skill '%s' not found in configuration\n\n", skillName)
		fmt.Println("Available skills:")
		if len(d.config.Skills) == 0 {
			fmt.Println("  (none configured)")
		} else {
			for name := range d.config.Skills {
				fmt.Printf("  - %s\n", name)
			}
		}
		return nil
	}

	fmt.Println("Skill Information:")
	fmt.Printf("  Name: %s\n", skillName)
	fmt.Printf("  Prompt: %s\n\n", skillPrompt)

	// Test the skill with OpenRouter
	fmt.Println("Testing skill with OpenRouter...")

	messages := []openrouter.Message{
		{
			Role:    "system",
			Content: "You are a helpful AI assistant analyzing a skill configuration.",
		},
		{
			Role:    "user",
			Content: fmt.Sprintf("Analyze this skill and provide debugging information:\n\nSkill Name: %s\nPrompt: %s\n\nProvide insights on:\n1. Clarity of the prompt\n2. Potential issues\n3. Suggestions for improvement", skillName, skillPrompt),
		},
	}

	resp, err := d.client.Chat(ctx, messages, d.config.DefaultModel)
	if err != nil {
		return fmt.Errorf("failed to test skill: %w", err)
	}

	if len(resp.Choices) > 0 {
		fmt.Println("\nAI Analysis:")
		fmt.Println(strings.Repeat("─", 60))
		fmt.Println(resp.Choices[0].Message.Content)
		fmt.Println(strings.Repeat("─", 60))
		fmt.Printf("\nTokens used: %d (prompt: %d, completion: %d)\n",
			resp.Usage.TotalTokens,
			resp.Usage.PromptTokens,
			resp.Usage.CompletionTokens)
	}

	return nil
}

func (d *DebugCommand) DebugRequest(ctx context.Context, request interface{}) error {
	fmt.Println("\n╔════════════════════════════════════════════════════════════╗")
	fmt.Println("║                    Request Debugger                        ║")
	fmt.Println("╚════════════════════════════════════════════════════════════╝\n")

	// Pretty print the request
	data, err := json.MarshalIndent(request, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	fmt.Println("Request JSON:")
	fmt.Println(strings.Repeat("─", 60))
	fmt.Println(string(data))
	fmt.Println(strings.Repeat("─", 60))

	return nil
}
