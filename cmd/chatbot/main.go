package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/yourusername/go-openrouter-chatbot/internal/chatbot"
	"github.com/yourusername/go-openrouter-chatbot/internal/config"
)

func main() {
	model := flag.String("model", "", "model to use for this session")
	systemPrompt := flag.String("system", "", "system prompt for this session")
	listModels := flag.Bool("models", false, "list available OpenRouter models and exit")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
		os.Exit(1)
	}

	bot := chatbot.New(cfg)
	if *model != "" {
		if err := bot.SetModel(*model, false); err != nil {
			fmt.Fprintf(os.Stderr, "Error setting model: %v\n", err)
			os.Exit(1)
		}
	}
	if *systemPrompt != "" {
		bot.SetSystemPrompt(*systemPrompt)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if *listModels {
		if err := bot.ProcessInput(ctx, "/models"); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if flag.NArg() > 0 {
		if err := bot.ProcessInput(ctx, strings.Join(flag.Args(), " ")); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	printWelcome()

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("\n> ")
		if !scanner.Scan() {
			break
		}

		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			continue
		}

		if input == "exit" || input == "quit" {
			fmt.Println("Goodbye!")
			break
		}

		if err := bot.ProcessInput(ctx, input); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Error reading input: %v\n", err)
		os.Exit(1)
	}
}

func printWelcome() {
	fmt.Println("╔════════════════════════════════════════════════════════════╗")
	fmt.Println("║        OpenRouter Chatbot - AI Assistant CLI              ║")
	fmt.Println("╚════════════════════════════════════════════════════════════╝")
	fmt.Println()
	fmt.Println("Available commands:")
	fmt.Println("  /keys           - Manage OpenRouter API keys")
	fmt.Println("  /models         - List available models")
	fmt.Println("  /openrouter     - Explore models, billing, keys, and usage")
	fmt.Println("  /model <id>     - Switch models")
	fmt.Println("  /skill          - Create and run reusable skills")
	fmt.Println("  /debug <skill>  - Debug a specific skill")
	fmt.Println("  /prompt         - Get AI prompt optimization suggestions")
	fmt.Println("  /mcp <query>    - MCP (Model Context Protocol) helper")
	fmt.Println("  /help           - Show this help message")
	fmt.Println("  exit/quit       - Exit the chatbot")
	fmt.Println()
	fmt.Println("Type your message or command to begin...")
}
