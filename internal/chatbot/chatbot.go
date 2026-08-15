package chatbot

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/yourusername/go-openrouter-chatbot/internal/commands"
	"github.com/yourusername/go-openrouter-chatbot/internal/config"
	"github.com/yourusername/go-openrouter-chatbot/internal/openrouter"
)

type Chatbot struct {
	config       *config.Config
	client       *openrouter.Client
	agent        *openrouter.Agent
	commands     map[string]CommandHandler
	systemPrompt string
}

type CommandHandler interface {
	Execute(ctx context.Context, args []string) error
}

func New(cfg *config.Config) *Chatbot {
	bot := &Chatbot{
		config:       cfg,
		commands:     make(map[string]CommandHandler),
		systemPrompt: "You are a helpful AI assistant. Provide clear, concise, and accurate responses.",
	}

	bot.refreshClient()
	return bot
}

func (b *Chatbot) ProcessInput(ctx context.Context, input string) error {
	// Check if it's a command
	if strings.HasPrefix(input, "/") {
		return b.processCommand(ctx, input)
	}

	// Regular chat message
	return b.chat(ctx, input)
}

func (b *Chatbot) processCommand(ctx context.Context, input string) error {
	parts := strings.Fields(input)
	if len(parts) == 0 {
		return fmt.Errorf("empty command")
	}

	cmdName := strings.TrimPrefix(parts[0], "/")
	args := parts[1:]

	// Special commands
	switch cmdName {
	case "help":
		return b.showHelp()
	case "clear":
		if b.agent != nil && b.client != nil {
			b.client.ResetAgentMemory(b.agent)
			fmt.Println("✓ Conversation history cleared!")
		}
		return nil
	case "history":
		return b.showHistory()
	case "model":
		return b.changeModel(args)
	case "models":
		return b.listModels(ctx)
	default:
		if handler, exists := b.commands[cmdName]; exists {
			if cmdName != "keys" && cmdName != "openrouter" && cmdName != "or" {
				if err := b.ensureClient(); err != nil {
					return err
				}
			}
			err := handler.Execute(ctx, args)
			if cmdName == "keys" {
				b.refreshClient()
			}
			return err
		}
		return fmt.Errorf("unknown command: /%s (type /help for available commands)", cmdName)
	}
}

func (b *Chatbot) chat(ctx context.Context, message string) error {
	if err := b.ensureClient(); err != nil {
		fmt.Println("\n⚠ No API key configured. Use /keys to set up your OpenRouter API key.")
		return nil
	}

	if b.agent == nil {
		return fmt.Errorf("agent not initialized")
	}

	// Send message to agent
	resp, err := b.client.AgentChat(ctx, b.agent, message)
	if err != nil {
		return fmt.Errorf("chat error: %w", err)
	}

	// Display response
	fmt.Println()
	fmt.Println(resp.Message)
	fmt.Println()
	fmt.Printf("─ %d tokens | %s\n", resp.TokensUsed, resp.Metadata["model"])

	return nil
}

func (b *Chatbot) showHelp() error {
	fmt.Println("\n╔════════════════════════════════════════════════════════════╗")
	fmt.Println("║              OpenRouter Chatbot - Help                     ║")
	fmt.Println("╚════════════════════════════════════════════════════════════╝")
	fmt.Println()
	fmt.Println("General Commands:")
	fmt.Println("  /help          - Show this help message")
	fmt.Println("  /clear         - Clear conversation history")
	fmt.Println("  /history       - Show conversation history")
	fmt.Println("  /model <name>  - Change AI model")
	fmt.Println("  /models        - List available models")
	fmt.Println()
	fmt.Println("Feature Commands:")
	fmt.Println("  /keys          - Manage OpenRouter API keys")
	fmt.Println("  /openrouter    - Explore models, billing, keys, and usage")
	fmt.Println("  /skill         - Skill toolkit (create, run, manage skills)")
	fmt.Println("  /debug <skill> - Debug a specific skill")
	fmt.Println("  /prompt        - AI prompt optimization helper")
	fmt.Println("  /mcp           - Model Context Protocol helper")
	fmt.Println()
	fmt.Println("Simply type your message to chat with the AI assistant.")
	fmt.Println("Type 'exit' or 'quit' to close the chatbot.")
	return nil
}

func (b *Chatbot) showHistory() error {
	if b.agent == nil || b.client == nil {
		fmt.Println("\n⚠ No conversation history available.")
		return nil
	}

	memory := b.client.GetAgentMemory(b.agent)
	if len(memory) == 0 {
		fmt.Println("\n✓ Conversation history is empty.")
		return nil
	}

	fmt.Println("\n╔════════════════════════════════════════════════════════════╗")
	fmt.Println("║                 Conversation History                       ║")
	fmt.Print("╚════════════════════════════════════════════════════════════╝\n\n")

	for i, msg := range memory {
		role := strings.ToUpper(msg.Role)
		fmt.Printf("[%d] %s:\n%s\n\n", i+1, role, msg.Content)
	}

	fmt.Printf("Total messages: %d\n", len(memory))
	return nil
}

func (b *Chatbot) changeModel(args []string) error {
	if len(args) == 0 {
		fmt.Printf("\nCurrent model: %s\n", b.config.DefaultModel)
		fmt.Println("\nUsage: /model <model-name>")
		fmt.Println("Example: /model anthropic/claude-3.5-sonnet")
		return nil
	}

	if err := b.SetModel(args[0], true); err != nil {
		return err
	}

	fmt.Printf("✓ Model changed to: %s\n", args[0])
	return nil
}

func (b *Chatbot) listModels(ctx context.Context) error {
	if b.client == nil {
		return fmt.Errorf("API key not configured")
	}

	fmt.Println("\nFetching available models...")
	models, err := b.client.ListModels(ctx)
	if err != nil {
		return fmt.Errorf("failed to list models: %w", err)
	}

	fmt.Println("\n╔════════════════════════════════════════════════════════════╗")
	fmt.Println("║                  Available Models                          ║")
	fmt.Print("╚════════════════════════════════════════════════════════════╝\n\n")

	providers := make(map[string][]openrouter.Model)
	for _, model := range models {
		parts := strings.Split(model.ID, "/")
		if len(parts) > 0 {
			provider := parts[0]
			providers[provider] = append(providers[provider], model)
		}
	}

	providerNames := make([]string, 0, len(providers))
	for provider := range providers {
		providerNames = append(providerNames, provider)
	}
	sort.Strings(providerNames)

	for provider, providerModels := range providers {
		sort.Slice(providerModels, func(i, j int) bool {
			return providerModels[i].ID < providerModels[j].ID
		})
		providers[provider] = providerModels
	}

	for _, provider := range providerNames {
		providerModels := providers[provider]
		fmt.Printf("\n%s:\n", strings.ToUpper(provider))
		for _, model := range providerModels {
			fmt.Printf("  • %s\n", model.ID)
			if model.Description != "" && len(model.Description) < 80 {
				fmt.Printf("    %s\n", model.Description)
			}
		}
	}

	fmt.Printf("\nTotal models: %d\n", len(models))
	fmt.Printf("Current model: %s\n", b.config.DefaultModel)
	return nil
}

func (b *Chatbot) SetModel(model string, persist bool) error {
	model = strings.TrimSpace(model)
	if model == "" {
		return fmt.Errorf("model cannot be empty")
	}

	b.config.DefaultModel = model
	if b.agent != nil {
		b.agent.Model = model
	}

	if persist {
		if err := b.config.Save(); err != nil {
			return fmt.Errorf("failed to save model preference: %w", err)
		}
	}

	return nil
}

func (b *Chatbot) SetSystemPrompt(prompt string) {
	prompt = strings.TrimSpace(prompt)
	if prompt == "" {
		return
	}
	b.systemPrompt = prompt
	if b.agent != nil {
		b.agent.SystemPrompt = prompt
	}
}

func (b *Chatbot) ensureClient() error {
	if b.client != nil {
		return nil
	}
	if b.config.APIKey == "" {
		return fmt.Errorf("API key not configured")
	}
	b.refreshClient()
	if b.client == nil {
		return fmt.Errorf("API key not configured")
	}
	return nil
}

func (b *Chatbot) refreshClient() {
	if strings.TrimSpace(b.config.APIKey) == "" {
		b.client = nil
		b.agent = nil
		b.commands = map[string]CommandHandler{
			"keys":       commands.NewKeysCommand(b.config),
			"openrouter": commands.NewOpenRouterCommand(b.config, nil),
			"or":         commands.NewOpenRouterCommand(b.config, nil),
		}
		return
	}

	b.client = openrouter.NewClient(b.config.APIKey)
	b.agent = &openrouter.Agent{
		ID:           "default",
		Name:         "OpenRouter Assistant",
		Description:  "General-purpose AI assistant powered by OpenRouter",
		Model:        b.config.DefaultModel,
		SystemPrompt: b.systemPrompt,
		Memory:       make([]openrouter.Message, 0),
	}
	_ = b.client.CreateAgent(b.agent)

	b.commands = map[string]CommandHandler{
		"keys":       commands.NewKeysCommand(b.config),
		"openrouter": commands.NewOpenRouterCommand(b.config, b.client),
		"or":         commands.NewOpenRouterCommand(b.config, b.client),
		"debug":      commands.NewDebugCommand(b.config, b.client),
		"skill":      commands.NewSkillCommand(b.config, b.client),
		"prompt":     commands.NewPromptCommand(b.config, b.client),
		"mcp":        commands.NewMCPCommand(b.config, b.client),
	}
}
