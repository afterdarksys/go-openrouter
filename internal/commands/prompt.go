package commands

import (
	"context"
	"fmt"
	"strings"

	"github.com/yourusername/go-openrouter-chatbot/internal/config"
	"github.com/yourusername/go-openrouter-chatbot/internal/openrouter"
)

type PromptCommand struct {
	config *config.Config
	client *openrouter.Client
}

func NewPromptCommand(cfg *config.Config, client *openrouter.Client) *PromptCommand {
	return &PromptCommand{
		config: cfg,
		client: client,
	}
}

func (p *PromptCommand) Execute(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return p.showHelp()
	}

	action := args[0]
	switch action {
	case "analyze":
		return p.analyzePrompt(ctx, args[1:])
	case "optimize":
		return p.optimizePrompt(ctx, args[1:])
	case "generate":
		return p.generatePrompt(ctx, args[1:])
	case "compare":
		return p.comparePrompts(ctx, args[1:])
	default:
		// Treat as direct prompt input for optimization
		return p.optimizePrompt(ctx, args)
	}
}

func (p *PromptCommand) showHelp() error {
	fmt.Println("\n╔════════════════════════════════════════════════════════════╗")
	fmt.Println("║                  AI Prompt Helper                          ║")
	fmt.Println("╚════════════════════════════════════════════════════════════╝")
	fmt.Println()
	fmt.Println("Available commands:")
	fmt.Println("  /prompt analyze <text>   - Analyze prompt effectiveness")
	fmt.Println("  /prompt optimize <text>  - Get optimization suggestions")
	fmt.Println("  /prompt generate <goal>  - Generate prompt for a goal")
	fmt.Println("  /prompt compare <p1> | <p2> - Compare two prompts")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  /prompt analyze Write a poem")
	fmt.Println("  /prompt optimize Summarize this text")
	fmt.Println("  /prompt generate Create a code review assistant")
	return nil
}

func (p *PromptCommand) analyzePrompt(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: /prompt analyze <prompt-text>")
	}

	promptText := strings.Join(args, " ")

	fmt.Println("\n╔════════════════════════════════════════════════════════════╗")
	fmt.Println("║                  Prompt Analysis                           ║")
	fmt.Print("╚════════════════════════════════════════════════════════════╝\n\n")

	systemPrompt := `You are an expert in prompt engineering and AI interaction.
Analyze the given prompt and provide:
1. Clarity score (1-10)
2. Specificity score (1-10)
3. Potential issues or ambiguities
4. Strengths of the prompt
5. Areas for improvement

Be concise but thorough.`

	messages := []openrouter.Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: fmt.Sprintf("Analyze this prompt:\n\n%s", promptText)},
	}

	resp, err := p.client.Chat(ctx, messages, p.config.DefaultModel)
	if err != nil {
		return fmt.Errorf("failed to analyze prompt: %w", err)
	}

	if len(resp.Choices) > 0 {
		fmt.Println("Analysis:")
		fmt.Println(strings.Repeat("─", 60))
		fmt.Println(resp.Choices[0].Message.Content)
		fmt.Println(strings.Repeat("─", 60))
		fmt.Printf("\nTokens used: %d\n", resp.Usage.TotalTokens)
	}

	return nil
}

func (p *PromptCommand) optimizePrompt(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: /prompt optimize <prompt-text>")
	}

	promptText := strings.Join(args, " ")

	fmt.Println("\n╔════════════════════════════════════════════════════════════╗")
	fmt.Println("║                 Prompt Optimization                        ║")
	fmt.Print("╚════════════════════════════════════════════════════════════╝\n\n")

	systemPrompt := `You are an expert in prompt engineering.
Given a user's prompt, provide:
1. An optimized version of the prompt
2. Explanation of what was improved
3. Alternative variations to consider
4. Best practices applied

Format your response clearly with sections.`

	messages := []openrouter.Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: fmt.Sprintf("Optimize this prompt:\n\n%s", promptText)},
	}

	resp, err := p.client.Chat(ctx, messages, p.config.DefaultModel)
	if err != nil {
		return fmt.Errorf("failed to optimize prompt: %w", err)
	}

	if len(resp.Choices) > 0 {
		fmt.Println("Optimization Suggestions:")
		fmt.Println(strings.Repeat("─", 60))
		fmt.Println(resp.Choices[0].Message.Content)
		fmt.Println(strings.Repeat("─", 60))
		fmt.Printf("\nTokens used: %d\n", resp.Usage.TotalTokens)
	}

	return nil
}

func (p *PromptCommand) generatePrompt(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: /prompt generate <goal-description>")
	}

	goal := strings.Join(args, " ")

	fmt.Println("\n╔════════════════════════════════════════════════════════════╗")
	fmt.Println("║                  Prompt Generation                         ║")
	fmt.Print("╚════════════════════════════════════════════════════════════╝\n\n")

	systemPrompt := `You are an expert prompt engineer.
Given a goal, create an effective prompt that would help achieve it.
Provide:
1. A well-crafted prompt
2. Explanation of the prompt structure
3. Tips for using it effectively
4. Variations for different use cases`

	messages := []openrouter.Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: fmt.Sprintf("Generate a prompt for this goal:\n\n%s", goal)},
	}

	resp, err := p.client.Chat(ctx, messages, p.config.DefaultModel)
	if err != nil {
		return fmt.Errorf("failed to generate prompt: %w", err)
	}

	if len(resp.Choices) > 0 {
		fmt.Println("Generated Prompt:")
		fmt.Println(strings.Repeat("─", 60))
		fmt.Println(resp.Choices[0].Message.Content)
		fmt.Println(strings.Repeat("─", 60))
		fmt.Printf("\nTokens used: %d\n", resp.Usage.TotalTokens)
	}

	return nil
}

func (p *PromptCommand) comparePrompts(ctx context.Context, args []string) error {
	input := strings.Join(args, " ")
	parts := strings.Split(input, "|")

	if len(parts) != 2 {
		return fmt.Errorf("usage: /prompt compare <prompt1> | <prompt2>")
	}

	prompt1 := strings.TrimSpace(parts[0])
	prompt2 := strings.TrimSpace(parts[1])

	fmt.Println("\n╔════════════════════════════════════════════════════════════╗")
	fmt.Println("║                   Prompt Comparison                        ║")
	fmt.Print("╚════════════════════════════════════════════════════════════╝\n\n")

	systemPrompt := `You are an expert in prompt engineering.
Compare two prompts and provide:
1. Effectiveness comparison
2. Strengths and weaknesses of each
3. Which one is better and why
4. Recommendations for improvement

Be objective and detailed in your analysis.`

	messages := []openrouter.Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: fmt.Sprintf("Compare these prompts:\n\nPrompt 1: %s\n\nPrompt 2: %s", prompt1, prompt2)},
	}

	resp, err := p.client.Chat(ctx, messages, p.config.DefaultModel)
	if err != nil {
		return fmt.Errorf("failed to compare prompts: %w", err)
	}

	if len(resp.Choices) > 0 {
		fmt.Println("Comparison:")
		fmt.Println(strings.Repeat("─", 60))
		fmt.Println(resp.Choices[0].Message.Content)
		fmt.Println(strings.Repeat("─", 60))
		fmt.Printf("\nTokens used: %d\n", resp.Usage.TotalTokens)
	}

	return nil
}
