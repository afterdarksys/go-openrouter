package commands

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/yourusername/go-openrouter-chatbot/internal/config"
	"github.com/yourusername/go-openrouter-chatbot/internal/openrouter"
)

type KeysCommand struct {
	config *config.Config
}

func NewKeysCommand(cfg *config.Config) *KeysCommand {
	return &KeysCommand{config: cfg}
}

func (k *KeysCommand) Execute(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return k.showMenu(ctx)
	}

	switch args[0] {
	case "add", "set":
		return k.addKey(ctx, args[1:])
	case "show", "view":
		return k.showKey()
	case "test", "validate":
		return k.testKey(ctx)
	case "delete", "remove":
		return k.deleteKey()
	default:
		return fmt.Errorf("unknown subcommand: %s", args[0])
	}
}

func (k *KeysCommand) showMenu(ctx context.Context) error {
	fmt.Println("\n╔════════════════════════════════════════════════════════════╗")
	fmt.Println("║              OpenRouter API Key Management                ║")
	fmt.Println("╚════════════════════════════════════════════════════════════╝")
	fmt.Println()

	hasKey := k.config.GetAPIKey() != ""
	if hasKey {
		fmt.Println("✓ API Key: Configured")
		fmt.Println()
	} else {
		fmt.Println("✗ API Key: Not configured")
		fmt.Println()
	}

	fmt.Println("Available actions:")
	fmt.Println("  1. Add/Update API key")
	if hasKey {
		fmt.Println("  2. Show API key")
		fmt.Println("  3. Test API key")
		fmt.Println("  4. Delete API key")
	}
	fmt.Println()
	fmt.Print("Select an action (or 'back' to return): ")

	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		return fmt.Errorf("failed to read input")
	}

	choice := strings.TrimSpace(scanner.Text())
	switch choice {
	case "1":
		return k.addKey(ctx, nil)
	case "2":
		if hasKey {
			return k.showKey()
		}
		return fmt.Errorf("invalid choice")
	case "3":
		if hasKey {
			return k.testKey(ctx)
		}
		return fmt.Errorf("invalid choice")
	case "4":
		if hasKey {
			return k.deleteKey()
		}
		return fmt.Errorf("invalid choice")
	case "back":
		return nil
	default:
		return fmt.Errorf("invalid choice")
	}
}

func (k *KeysCommand) addKey(ctx context.Context, args []string) error {
	var apiKey string

	if len(args) > 0 {
		apiKey = args[0]
	} else {
		fmt.Println("\nEnter your OpenRouter API key")
		fmt.Println("(Get one at: https://openrouter.ai/keys)")
		fmt.Print("API Key: ")

		scanner := bufio.NewScanner(os.Stdin)
		if !scanner.Scan() {
			return fmt.Errorf("failed to read API key")
		}
		apiKey = strings.TrimSpace(scanner.Text())
	}

	if apiKey == "" {
		return fmt.Errorf("API key cannot be empty")
	}

	// Validate the key
	fmt.Println("\nValidating API key...")
	client := openrouter.NewClient(apiKey)
	if err := client.ValidateKey(ctx); err != nil {
		return fmt.Errorf("invalid API key: %w", err)
	}

	// Save the key
	if err := k.config.SetAPIKey(apiKey); err != nil {
		return fmt.Errorf("failed to save API key: %w", err)
	}

	fmt.Println("✓ API key validated and saved successfully!")
	return nil
}

func (k *KeysCommand) showKey() error {
	apiKey := k.config.GetAPIKey()
	if apiKey == "" {
		return fmt.Errorf("no API key configured")
	}

	// Show partial key for security
	if len(apiKey) > 20 {
		fmt.Printf("\nAPI Key: %s...%s\n", apiKey[:8], apiKey[len(apiKey)-8:])
	} else {
		fmt.Printf("\nAPI Key: %s\n", apiKey)
	}

	fmt.Print("\nShow full key? (y/N): ")
	scanner := bufio.NewScanner(os.Stdin)
	if scanner.Scan() {
		response := strings.ToLower(strings.TrimSpace(scanner.Text()))
		if response == "y" || response == "yes" {
			fmt.Printf("\nFull API Key: %s\n", apiKey)
		}
	}

	return nil
}

func (k *KeysCommand) testKey(ctx context.Context) error {
	apiKey := k.config.GetAPIKey()
	if apiKey == "" {
		return fmt.Errorf("no API key configured")
	}

	fmt.Println("\nTesting API key...")
	client := openrouter.NewClient(apiKey)

	if err := client.ValidateKey(ctx); err != nil {
		fmt.Println("✗ API key is invalid")
		return err
	}

	fmt.Println("✓ API key is valid!")

	// Try to list models
	fmt.Println("\nFetching available models...")
	models, err := client.ListModels(ctx)
	if err != nil {
		return fmt.Errorf("failed to fetch models: %w", err)
	}

	fmt.Printf("✓ Successfully connected! Found %d available models.\n", len(models))

	// Show a few example models
	if len(models) > 0 {
		fmt.Println("\nSample models:")
		count := 5
		if len(models) < count {
			count = len(models)
		}
		for i := 0; i < count; i++ {
			fmt.Printf("  - %s\n", models[i].ID)
		}
	}

	return nil
}

func (k *KeysCommand) deleteKey() error {
	fmt.Print("\nAre you sure you want to delete the API key? (y/N): ")
	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		return fmt.Errorf("failed to read input")
	}

	response := strings.ToLower(strings.TrimSpace(scanner.Text()))
	if response != "y" && response != "yes" {
		fmt.Println("Cancelled.")
		return nil
	}

	if err := k.config.SetAPIKey(""); err != nil {
		return fmt.Errorf("failed to delete API key: %w", err)
	}

	fmt.Println("✓ API key deleted successfully!")
	return nil
}
