package commands

import (
	"context"
	"fmt"
	"strings"

	"github.com/yourusername/go-openrouter-chatbot/internal/config"
	"github.com/yourusername/go-openrouter-chatbot/internal/openrouter"
)

type MCPCommand struct {
	config *config.Config
	client *openrouter.Client
}

func NewMCPCommand(cfg *config.Config, client *openrouter.Client) *MCPCommand {
	return &MCPCommand{
		config: cfg,
		client: client,
	}
}

func (m *MCPCommand) Execute(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return m.showHelp()
	}

	action := args[0]
	switch action {
	case "explain":
		return m.explainMCP(ctx, args[1:])
	case "server":
		return m.serverInfo(ctx, args[1:])
	case "tool":
		return m.toolInfo(ctx, args[1:])
	case "resource":
		return m.resourceInfo(ctx, args[1:])
	case "example":
		return m.generateExample(ctx, args[1:])
	case "validate":
		return m.validateConfig(ctx, args[1:])
	default:
		// Treat as a general MCP query
		return m.generalQuery(ctx, args)
	}
}

func (m *MCPCommand) showHelp() error {
	fmt.Println("\n╔════════════════════════════════════════════════════════════╗")
	fmt.Println("║          Model Context Protocol (MCP) Helper              ║")
	fmt.Println("╚════════════════════════════════════════════════════════════╝")
	fmt.Println()
	fmt.Println("MCP enables AI models to securely access context through")
	fmt.Println("standardized servers providing tools, resources, and prompts.")
	fmt.Println()
	fmt.Println("Available commands:")
	fmt.Println("  /mcp explain <topic>     - Explain MCP concepts")
	fmt.Println("  /mcp server <query>      - Get info about MCP servers")
	fmt.Println("  /mcp tool <name>         - Get info about MCP tools")
	fmt.Println("  /mcp resource <type>     - Get info about MCP resources")
	fmt.Println("  /mcp example <use-case>  - Generate MCP implementation example")
	fmt.Println("  /mcp validate <config>   - Validate MCP configuration")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  /mcp explain servers")
	fmt.Println("  /mcp server filesystem")
	fmt.Println("  /mcp example create server for database access")
	return nil
}

func (m *MCPCommand) explainMCP(ctx context.Context, args []string) error {
	topic := strings.Join(args, " ")
	if topic == "" {
		topic = "overview"
	}

	fmt.Println("\n╔════════════════════════════════════════════════════════════╗")
	fmt.Println("║                  MCP Explanation                           ║")
	fmt.Print("╚════════════════════════════════════════════════════════════╝\n\n")

	systemPrompt := `You are an expert on the Model Context Protocol (MCP).
MCP is a protocol that enables AI models to securely access context through standardized servers.

Explain the requested topic clearly and concisely, including:
1. Core concepts
2. How it works
3. Common use cases
4. Best practices
5. Code examples where relevant

Focus on practical, actionable information.`

	messages := []openrouter.Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: fmt.Sprintf("Explain MCP topic: %s", topic)},
	}

	resp, err := m.client.Chat(ctx, messages, m.config.DefaultModel)
	if err != nil {
		return fmt.Errorf("failed to get explanation: %w", err)
	}

	if len(resp.Choices) > 0 {
		fmt.Println(resp.Choices[0].Message.Content)
		fmt.Println(strings.Repeat("─", 60))
		fmt.Printf("\nTokens used: %d\n", resp.Usage.TotalTokens)
	}

	return nil
}

func (m *MCPCommand) serverInfo(ctx context.Context, args []string) error {
	query := strings.Join(args, " ")
	if query == "" {
		return fmt.Errorf("usage: /mcp server <query>")
	}

	fmt.Println("\n╔════════════════════════════════════════════════════════════╗")
	fmt.Println("║                MCP Server Information                      ║")
	fmt.Print("╚════════════════════════════════════════════════════════════╝\n\n")

	systemPrompt := `You are an expert on MCP (Model Context Protocol) servers.
Provide detailed information about MCP servers, including:
1. Server architecture and design
2. Available server types and implementations
3. Configuration requirements
4. Security considerations
5. Example server implementations

Be specific and provide code examples where appropriate.`

	messages := []openrouter.Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: fmt.Sprintf("MCP server query: %s", query)},
	}

	resp, err := m.client.Chat(ctx, messages, m.config.DefaultModel)
	if err != nil {
		return fmt.Errorf("failed to get server info: %w", err)
	}

	if len(resp.Choices) > 0 {
		fmt.Println(resp.Choices[0].Message.Content)
		fmt.Println(strings.Repeat("─", 60))
		fmt.Printf("\nTokens used: %d\n", resp.Usage.TotalTokens)
	}

	return nil
}

func (m *MCPCommand) toolInfo(ctx context.Context, args []string) error {
	toolName := strings.Join(args, " ")
	if toolName == "" {
		return fmt.Errorf("usage: /mcp tool <name>")
	}

	fmt.Println("\n╔════════════════════════════════════════════════════════════╗")
	fmt.Println("║                  MCP Tool Information                      ║")
	fmt.Print("╚════════════════════════════════════════════════════════════╝\n\n")

	systemPrompt := `You are an expert on MCP (Model Context Protocol) tools.
Provide detailed information about MCP tools, including:
1. Tool definition and purpose
2. Input/output schemas
3. Implementation examples
4. Best practices for tool design
5. Common patterns and anti-patterns

Provide practical, working examples.`

	messages := []openrouter.Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: fmt.Sprintf("MCP tool query: %s", toolName)},
	}

	resp, err := m.client.Chat(ctx, messages, m.config.DefaultModel)
	if err != nil {
		return fmt.Errorf("failed to get tool info: %w", err)
	}

	if len(resp.Choices) > 0 {
		fmt.Println(resp.Choices[0].Message.Content)
		fmt.Println(strings.Repeat("─", 60))
		fmt.Printf("\nTokens used: %d\n", resp.Usage.TotalTokens)
	}

	return nil
}

func (m *MCPCommand) resourceInfo(ctx context.Context, args []string) error {
	resourceType := strings.Join(args, " ")
	if resourceType == "" {
		return fmt.Errorf("usage: /mcp resource <type>")
	}

	fmt.Println("\n╔════════════════════════════════════════════════════════════╗")
	fmt.Println("║               MCP Resource Information                     ║")
	fmt.Print("╚════════════════════════════════════════════════════════════╝\n\n")

	systemPrompt := `You are an expert on MCP (Model Context Protocol) resources.
Provide detailed information about MCP resources, including:
1. Resource types and schemas
2. How to expose resources
3. Resource URIs and addressing
4. Caching and updates
5. Implementation examples

Focus on practical implementation details.`

	messages := []openrouter.Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: fmt.Sprintf("MCP resource query: %s", resourceType)},
	}

	resp, err := m.client.Chat(ctx, messages, m.config.DefaultModel)
	if err != nil {
		return fmt.Errorf("failed to get resource info: %w", err)
	}

	if len(resp.Choices) > 0 {
		fmt.Println(resp.Choices[0].Message.Content)
		fmt.Println(strings.Repeat("─", 60))
		fmt.Printf("\nTokens used: %d\n", resp.Usage.TotalTokens)
	}

	return nil
}

func (m *MCPCommand) generateExample(ctx context.Context, args []string) error {
	useCase := strings.Join(args, " ")
	if useCase == "" {
		return fmt.Errorf("usage: /mcp example <use-case>")
	}

	fmt.Println("\n╔════════════════════════════════════════════════════════════╗")
	fmt.Println("║                MCP Implementation Example                  ║")
	fmt.Print("╚════════════════════════════════════════════════════════════╝\n\n")

	systemPrompt := `You are an expert MCP (Model Context Protocol) developer.
Generate a complete, working example implementation for the given use case.
Include:
1. Server setup code
2. Tool/resource definitions
3. Configuration
4. Usage examples
5. Error handling

Provide production-ready code with comments explaining key concepts.`

	messages := []openrouter.Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: fmt.Sprintf("Generate MCP implementation for: %s", useCase)},
	}

	resp, err := m.client.Chat(ctx, messages, m.config.DefaultModel)
	if err != nil {
		return fmt.Errorf("failed to generate example: %w", err)
	}

	if len(resp.Choices) > 0 {
		fmt.Println(resp.Choices[0].Message.Content)
		fmt.Println(strings.Repeat("─", 60))
		fmt.Printf("\nTokens used: %d\n", resp.Usage.TotalTokens)
	}

	return nil
}

func (m *MCPCommand) validateConfig(ctx context.Context, args []string) error {
	configText := strings.Join(args, " ")
	if configText == "" {
		return fmt.Errorf("usage: /mcp validate <config-json>")
	}

	fmt.Println("\n╔════════════════════════════════════════════════════════════╗")
	fmt.Println("║              MCP Configuration Validation                  ║")
	fmt.Print("╚════════════════════════════════════════════════════════════╝\n\n")

	systemPrompt := `You are an expert on MCP (Model Context Protocol) configuration.
Validate the provided MCP configuration and:
1. Check for syntax errors
2. Verify required fields
3. Identify security issues
4. Suggest improvements
5. Check compatibility

Provide specific, actionable feedback.`

	messages := []openrouter.Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: fmt.Sprintf("Validate this MCP configuration:\n\n%s", configText)},
	}

	resp, err := m.client.Chat(ctx, messages, m.config.DefaultModel)
	if err != nil {
		return fmt.Errorf("failed to validate config: %w", err)
	}

	if len(resp.Choices) > 0 {
		fmt.Println(resp.Choices[0].Message.Content)
		fmt.Println(strings.Repeat("─", 60))
		fmt.Printf("\nTokens used: %d\n", resp.Usage.TotalTokens)
	}

	return nil
}

func (m *MCPCommand) generalQuery(ctx context.Context, args []string) error {
	query := strings.Join(args, " ")

	fmt.Println("\n╔════════════════════════════════════════════════════════════╗")
	fmt.Println("║                      MCP Query                             ║")
	fmt.Print("╚════════════════════════════════════════════════════════════╝\n\n")

	systemPrompt := `You are an expert on the Model Context Protocol (MCP).
Answer questions about MCP with detailed, accurate information.
Include examples, best practices, and practical guidance.`

	messages := []openrouter.Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: query},
	}

	resp, err := m.client.Chat(ctx, messages, m.config.DefaultModel)
	if err != nil {
		return fmt.Errorf("failed to process query: %w", err)
	}

	if len(resp.Choices) > 0 {
		fmt.Println(resp.Choices[0].Message.Content)
		fmt.Println(strings.Repeat("─", 60))
		fmt.Printf("\nTokens used: %d\n", resp.Usage.TotalTokens)
	}

	return nil
}
