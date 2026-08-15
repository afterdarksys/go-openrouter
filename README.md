# OpenRouter Chatbot

A powerful CLI chatbot built in Go, powered by OpenRouter API with support for multiple AI models, skills, agents, and advanced features.

## Features

- **Multi-Model Support**: Access 100+ AI models through OpenRouter
- **Skills Toolkit**: Create, manage, and execute custom AI skills
- **Agent System**: Persistent conversation agents with memory
- **Prompt Helper**: AI-powered prompt optimization and analysis
- **MCP Helper**: Model Context Protocol guidance and examples
- **Skill Debugging**: Test and validate your AI skills
- **API Key Management**: Secure key storage and validation
- **OpenRouter Explorer**: Query models, pricing, billing credits, key usage, activity, and generation metadata

## Installation

### Prerequisites

- Go 1.21 or higher
- OpenRouter API key (get one at https://openrouter.ai/keys)

### Build from Source

```bash
# Clone the repository
git clone <your-repo-url>
cd go-openrouter

# Build the chatbot
go build -o chatbot ./cmd/chatbot

# Run the chatbot
./chatbot
```

## Quick Start

1. **Set up your API key**:
   ```
   > /keys
   ```
   Follow the prompts to add your OpenRouter API key.

2. **Start chatting**:
   ```
   > Hello! How are you?
   ```

3. **Try a skill**:
   ```
   > /skill add
   ```

## Commands

### General Commands

- `/help` - Show help message
- `/clear` - Clear conversation history
- `/history` - Show conversation history
- `/model <name>` - Change AI model
- `/models` - List available models
- `/openrouter` - Explore OpenRouter models, billing, keys, usage, and activity

### API Key Management

```
/keys              # Interactive menu
/keys add          # Add/update API key
/keys show         # Show current API key
/keys test         # Validate API key
/keys delete       # Remove API key
```

### OpenRouter Explorer

```
/openrouter help                         # Show explorer help
/openrouter models claude --sort newest  # Search model catalog
/openrouter models --free --limit 20     # List free models
/openrouter models --provider openai --param tools --json
/openrouter billing                      # Show credits, usage, and remaining balance
/openrouter key                          # Show current API key usage and limits
/openrouter keys --disabled              # List account API keys (management key required)
/openrouter activity --date 2026-08-15   # Show account activity (management key required)
/openrouter generation <id>              # Show generation usage metadata
```

`/or` is a short alias for `/openrouter`.

### Skill Toolkit

```
/skill             # Interactive skill menu
/skill list        # List all skills
/skill add         # Create a new skill
/skill run <name>  # Execute a skill
/skill test <name> # Test a skill
/skill delete      # Remove a skill
/skill export      # Export skills
```

### Skill Debugging

```
/debug <skill-name>  # Debug and analyze a skill
```

### Prompt Helper

```
/prompt analyze <text>      # Analyze prompt effectiveness
/prompt optimize <text>     # Get optimization suggestions
/prompt generate <goal>     # Generate prompt for a goal
/prompt compare <p1> | <p2> # Compare two prompts
```

### MCP Helper

```
/mcp explain <topic>        # Explain MCP concepts
/mcp server <query>         # Get info about MCP servers
/mcp tool <name>            # Get info about MCP tools
/mcp resource <type>        # Get info about MCP resources
/mcp example <use-case>     # Generate implementation example
/mcp validate <config>      # Validate MCP configuration
```

## Configuration

Configuration is stored in `~/.config/openrouter-chatbot/config.json`

### Example Config

```json
{
  "api_key": "sk-or-v1-...",
  "default_model": "anthropic/claude-3.5-sonnet",
  "skills": {
    "code-review": "You are an expert code reviewer. Analyze code for bugs, style, and improvements.",
    "summarizer": "Summarize the following text concisely while preserving key points."
  }
}
```

## Skills

Skills are reusable AI prompts that can be executed with different inputs. They're perfect for:

- Code reviews
- Text summarization
- Translation
- Data analysis
- Custom AI workflows

### Creating a Skill

```
> /skill add
Skill name: translator
Skill prompt: You are a professional translator. Translate the following text to Spanish.
✓ Skill 'translator' created successfully!
```

### Using a Skill

```
> /skill run translator Hello, how are you?

Executing skill 'translator'...
────────────────────────────────────────────────────────────
Hola, ¿cómo estás?
────────────────────────────────────────────────────────────
Tokens used: 45 | Model: anthropic/claude-3.5-sonnet
```

## Agents

The chatbot uses an agent system that maintains conversation context and memory across messages.

### Agent Features

- Persistent conversation history
- Customizable system prompts
- Multi-turn conversations
- Memory management

## Available Models

The chatbot supports all models available through OpenRouter, including:

- Anthropic Claude (3.5 Sonnet, 3 Opus, etc.)
- OpenAI GPT (4, 3.5-turbo, etc.)
- Google Gemini
- Meta Llama
- Mistral
- And many more!

Use `/models` to see the full list of available models.
Use `/openrouter models` for filtered catalog queries with pricing, context windows, modalities, providers, and supported parameters.

## Development

### Project Structure

```
go-openrouter/
├── cmd/
│   └── chatbot/          # Main CLI application
│       └── main.go
├── internal/
│   ├── chatbot/          # Chatbot core logic
│   │   └── chatbot.go
│   ├── commands/         # Command handlers
│   │   ├── debug.go
│   │   ├── keys.go
│   │   ├── mcp.go
│   │   ├── prompt.go
│   │   └── skill.go
│   ├── config/           # Configuration management
│   │   └── config.go
│   └── openrouter/       # OpenRouter API client
│       ├── agents.go
│       ├── client.go
│       └── skills.go
├── go.mod
├── go.sum
└── README.md
```

### Adding New Commands

1. Create a new command handler in `internal/commands/`
2. Implement the `CommandHandler` interface
3. Register the command in `internal/chatbot/chatbot.go`

### Building

```bash
# Development build
go build -o chatbot ./cmd/chatbot

# Production build with optimizations
go build -ldflags="-s -w" -o chatbot ./cmd/chatbot

# Build for multiple platforms
GOOS=linux GOARCH=amd64 go build -o chatbot-linux ./cmd/chatbot
GOOS=darwin GOARCH=amd64 go build -o chatbot-macos ./cmd/chatbot
GOOS=windows GOARCH=amd64 go build -o chatbot.exe ./cmd/chatbot
```

## Security

- API keys are stored securely in your home directory with restricted permissions
- Keys are never logged or displayed in full
- All API communication uses HTTPS

## Troubleshooting

### "No API key configured" error
Run `/keys` to set up your OpenRouter API key.

### "Invalid API key" error
Verify your key at https://openrouter.ai/keys and update it with `/keys add`.

### Model not found
Use `/models` to see available models and ensure you're using a valid model ID.

## Contributing

Contributions are welcome! Please feel free to submit issues and pull requests.

## License

MIT License - see LICENSE file for details

## Acknowledgments

- Built with [OpenRouter API](https://openrouter.ai/)
- Supports models from Anthropic, OpenAI, Google, Meta, and more
