# OpenRouter Chatbot - Complete Feature List

## Core Features

### 🤖 AI Chat Interface
- Interactive command-line chatbot
- Persistent conversation memory
- Multi-turn conversations with context
- Support for 100+ AI models via OpenRouter
- Agent-based architecture

### 🔑 API Key Management (`/keys`)
- Secure API key storage
- Interactive key configuration
- Key validation and testing
- View/hide sensitive data
- Delete and update keys
- Automatic migration from local `openrouter_api` file

### 🎯 Skills Toolkit (`/skill`)
- Create custom reusable AI skills
- Save skills to persistent configuration
- Execute skills with custom inputs
- List all configured skills
- Test and validate skills
- Delete unused skills
- Export skills for backup
- Import skills (coming soon)

**Skill Use Cases:**
- Code review assistants
- Text summarizers
- Translators
- Data analyzers
- Content generators
- Custom AI workflows

### 🔍 Skill Debugging (`/debug`)
- Analyze skill configurations
- Get AI-powered feedback on skill prompts
- Identify potential issues
- Receive improvement suggestions
- Token usage tracking
- Performance metrics

### 📝 AI Prompt Helper (`/prompt`)
- **Analyze** - Evaluate prompt effectiveness with scoring
- **Optimize** - Get AI-powered optimization suggestions
- **Generate** - Create prompts from goal descriptions
- **Compare** - Side-by-side prompt comparison

**Capabilities:**
- Clarity and specificity scoring
- Best practices recommendations
- Alternative variations
- Structured prompt generation

### 🔌 MCP Helper (`/mcp`)
Model Context Protocol assistance for building AI integrations:

- **Explain** - Learn MCP concepts and architecture
- **Server** - Get MCP server implementation guidance
- **Tool** - Understand MCP tool definitions
- **Resource** - Learn about MCP resources
- **Example** - Generate working MCP implementations
- **Validate** - Check MCP configuration correctness

## Agent System

### OpenRouter Agents
- Persistent conversation agents
- Customizable system prompts
- Conversation memory management
- Multi-model support
- Context retention across messages

### Agent Features
- Reset memory (`/clear`)
- View conversation history (`/history`)
- Change agent behavior
- Token usage tracking

## Model Management

### Supported Models (`/models`)
Access to models from:
- **Anthropic** - Claude 3.5 Sonnet, Opus, Haiku
- **OpenAI** - GPT-4, GPT-3.5-turbo
- **Google** - Gemini Pro, Ultra
- **Meta** - Llama 2, Llama 3
- **Mistral** - Mistral 7B, Mixtral
- **And many more!**

### Model Commands
- `/models` - List all available models
- `/model <name>` - Switch current model
- View model descriptions and pricing
- Grouped by provider

## Configuration

### Auto-Configuration
- Creates config directory on first run
- Migrates existing API keys
- Saves user preferences
- Persistent skill storage

### Config Location
```
~/.config/openrouter-chatbot/config.json
```

### Config Structure
```json
{
  "api_key": "sk-or-v1-...",
  "default_model": "anthropic/claude-3.5-sonnet",
  "skills": {
    "skill-name": "skill-prompt"
  }
}
```

## Security Features

- API keys stored with restricted permissions (0600)
- Keys never logged in full
- Partial key display for verification
- Confirmation prompts for destructive actions
- HTTPS-only communication
- No credential exposure in errors

## User Experience

### Interactive Menus
- Context-aware command suggestions
- Guided workflows
- Clear error messages
- Progress feedback
- Token usage visibility

### Help System
- `/help` - Comprehensive command reference
- Command-specific help
- Usage examples
- Tips and best practices

### Conversation Management
- `/clear` - Clear conversation history
- `/history` - View message history
- Role-based message display
- Message count tracking

## Command Reference

### General Commands
```
/help          - Show help message
/clear         - Clear conversation
/history       - View history
/model <name>  - Change model
/models        - List models
exit/quit      - Exit chatbot
```

### Feature Commands
```
/keys          - API key management
/skill         - Skills toolkit
/debug <name>  - Debug skill
/prompt        - Prompt helper
/mcp           - MCP helper
```

## Technical Features

### Go Implementation
- Clean, idiomatic Go code
- Modular architecture
- Interface-based design
- Context support for cancellation
- Error handling

### API Integration
- OpenRouter API client
- HTTP request management
- Response parsing
- Error handling
- Timeout management

### File Structure
```
cmd/chatbot/          - CLI application
internal/chatbot/     - Core logic
internal/commands/    - Command handlers
internal/config/      - Configuration
internal/openrouter/  - API client
```

## Development Tools

### Makefile
```bash
make build        # Build binary
make run          # Build and run
make dev          # Development mode
make clean        # Clean artifacts
make test         # Run tests
make install      # Install to system
make build-all    # Multi-platform build
```

### Build Options
- Development builds
- Optimized releases
- Cross-platform compilation
- Multiple architectures

## Future Enhancements

### Planned Features
- Skill import from JSON/YAML
- Agent templates
- Skill marketplace
- Conversation export
- Custom MCP server integration
- Plugin system
- Streaming responses
- Rich terminal UI

### Extensibility
- Easy to add new commands
- Plugin-ready architecture
- Modular design
- Open for contributions

## Performance

### Optimizations
- Efficient API usage
- Minimal memory footprint
- Fast startup time
- Compiled binary
- No runtime dependencies

### Monitoring
- Token usage tracking
- Model identification
- Response time visibility
- Error logging

## Documentation

### Included Docs
- `README.md` - Full documentation
- `QUICKSTART.md` - Getting started guide
- `FEATURES.md` - This feature list
- Inline help commands
- Usage examples

## Use Cases

### Development
- Code review automation
- Documentation generation
- Bug analysis
- Refactoring suggestions

### Content Creation
- Writing assistance
- Text summarization
- Translation
- Content optimization

### Learning
- AI prompt engineering
- MCP protocol education
- Model comparison
- Best practices exploration

### Productivity
- Custom workflows
- Automated tasks
- Quick AI queries
- Research assistance

## Why This Chatbot?

✅ **Powerful** - Access to 100+ AI models
✅ **Flexible** - Custom skills for any task
✅ **Educational** - Learn prompting and MCP
✅ **Secure** - Protected API key storage
✅ **Fast** - Compiled Go binary
✅ **Open** - Extensible architecture
✅ **Free** - Pay only for API usage

## Getting Started

1. Build: `make build`
2. Run: `./chatbot`
3. Configure: `/keys`
4. Chat: Start typing!

See `QUICKSTART.md` for detailed instructions.
