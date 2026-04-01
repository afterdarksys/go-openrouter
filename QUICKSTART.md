# Quick Start Guide

## Installation

```bash
# Build the chatbot
make build

# Or use go directly
go build -o chatbot ./cmd/chatbot
```

## First Run

1. **Start the chatbot**:
   ```bash
   ./chatbot
   ```

2. **Configure your API key**:
   ```
   > /keys
   ```
   Select option 1 to add your OpenRouter API key.
   Get your key at: https://openrouter.ai/keys

3. **Test your setup**:
   ```
   > /keys test
   ```

## Example Session

```
> Hello! Can you help me with Go programming?

I'd be happy to help you with Go programming! What specific aspect
would you like assistance with? I can help with:
- Go syntax and best practices
- Concurrency patterns
- Package design
- Testing strategies
- And much more!

─ 127 tokens | anthropic/claude-3.5-sonnet

> /skill add
Skill name: go-expert
Skill prompt: You are an expert Go programmer. Provide clear, idiomatic Go solutions.
✓ Skill 'go-expert' created successfully!

> /skill run go-expert How do I create a buffered channel?

Executing skill 'go-expert'...
────────────────────────────────────────────────────────────
To create a buffered channel in Go, use the make function with
a capacity argument:

ch := make(chan int, 10)  // buffered channel with capacity 10

Buffered channels allow senders to send without blocking until
the buffer is full, and receivers can receive without blocking
until the buffer is empty.
────────────────────────────────────────────────────────────
Tokens used: 98 | Model: anthropic/claude-3.5-sonnet
```

## Common Tasks

### Change AI Model
```
> /models                           # List all available models
> /model anthropic/claude-3-opus    # Switch to Claude Opus
```

### Manage Skills
```
> /skill list                       # See all your skills
> /skill add                        # Create a new skill
> /skill run <name> <input>         # Execute a skill
> /debug <name>                     # Debug a skill
```

### Optimize Prompts
```
> /prompt analyze Write a function
> /prompt optimize Summarize this text
> /prompt generate Create a code reviewer
```

### Learn MCP
```
> /mcp explain servers
> /mcp example create server for database access
> /mcp tool filesystem
```

### Clear History
```
> /clear     # Clear conversation history
> /history   # View conversation history
```

## Tips

1. **Skills are persistent** - They're saved to config and available across sessions
2. **Conversation memory** - The agent remembers context within a session
3. **Model switching** - Try different models for different tasks
4. **Prompt helper** - Use `/prompt` to improve your prompts
5. **MCP helper** - Great for learning Model Context Protocol

## Configuration Location

Your config is stored at:
```
~/.config/openrouter-chatbot/config.json
```

## Troubleshooting

**"No API key configured"**
- Run `/keys` and add your OpenRouter API key

**"Invalid API key"**
- Verify your key at https://openrouter.ai/keys
- Update with `/keys add`

**Model errors**
- Use `/models` to see available models
- Some models require specific API permissions

## Next Steps

- Create custom skills for your workflow
- Try different AI models for different tasks
- Use the prompt helper to optimize your prompts
- Explore MCP for advanced AI integrations

Happy chatting!
