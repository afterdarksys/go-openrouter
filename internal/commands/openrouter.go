package commands

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/yourusername/go-openrouter-chatbot/internal/config"
	"github.com/yourusername/go-openrouter-chatbot/internal/openrouter"
)

type OpenRouterCommand struct {
	config *config.Config
	client *openrouter.Client
}

func NewOpenRouterCommand(cfg *config.Config, client *openrouter.Client) *OpenRouterCommand {
	return &OpenRouterCommand{
		config: cfg,
		client: client,
	}
}

func (o *OpenRouterCommand) Execute(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return o.showHelp()
	}

	switch args[0] {
	case "models", "landscape", "catalog", "search":
		if err := o.ensureClient(); err != nil {
			return err
		}
		return o.models(ctx, args[1:])
	case "billing", "credits", "balance":
		if err := o.ensureClient(); err != nil {
			return err
		}
		return o.billing(ctx, args[1:])
	case "key", "usage":
		if err := o.ensureClient(); err != nil {
			return err
		}
		return o.currentKey(ctx, args[1:])
	case "keys":
		if err := o.ensureClient(); err != nil {
			return err
		}
		return o.keys(ctx, args[1:])
	case "activity":
		if err := o.ensureClient(); err != nil {
			return err
		}
		return o.activity(ctx, args[1:])
	case "generation", "gen":
		if err := o.ensureClient(); err != nil {
			return err
		}
		return o.generation(ctx, args[1:])
	case "help":
		return o.showHelp()
	default:
		return fmt.Errorf("unknown openrouter subcommand: %s", args[0])
	}
}

func (o *OpenRouterCommand) ensureClient() error {
	if o.client == nil {
		return fmt.Errorf("API key not configured; run /keys add first")
	}
	return nil
}

func (o *OpenRouterCommand) showHelp() error {
	fmt.Println("\n╔════════════════════════════════════════════════════════════╗")
	fmt.Println("║                    OpenRouter Explorer                    ║")
	fmt.Println("╚════════════════════════════════════════════════════════════╝")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  /openrouter models [query] [flags]   - Search the model catalog")
	fmt.Println("  /openrouter billing                  - Show credits and remaining balance")
	fmt.Println("  /openrouter key                      - Show current API key usage/limits")
	fmt.Println("  /openrouter keys [--disabled]        - List account API keys")
	fmt.Println("  /openrouter activity [flags]         - Show 30-day account activity")
	fmt.Println("  /openrouter generation <id>          - Show generation usage metadata")
	fmt.Println()
	fmt.Println("Model flags:")
	fmt.Println("  --sort newest|most-popular|pricing-low-to-high|context-high-to-low")
	fmt.Println("  --provider <name>  --param <name>  --input text,image  --output text")
	fmt.Println("  --context <tokens> --max-price <dollars-per-token> --free --limit <n> --json")
	fmt.Println()
	fmt.Println("Activity flags:")
	fmt.Println("  --date YYYY-MM-DD --key <hash> --json")
	return nil
}

func (o *OpenRouterCommand) models(ctx context.Context, args []string) error {
	options, err := parseModelOptions(args)
	if err != nil {
		return err
	}

	models, err := o.client.ListModelsFiltered(ctx, options.filters)
	if err != nil {
		return fmt.Errorf("failed to query model catalog: %w", err)
	}
	if options.freeOnly {
		models = filterFreeModels(models)
	}
	if options.jsonOutput {
		return printJSON(models)
	}

	if options.limit <= 0 {
		options.limit = 40
	}
	if len(models) > options.limit {
		models = models[:options.limit]
	}

	fmt.Println("\n╔════════════════════════════════════════════════════════════╗")
	fmt.Println("║                    Model Landscape                        ║")
	fmt.Print("╚════════════════════════════════════════════════════════════╝\n\n")

	if len(models) == 0 {
		fmt.Println("No models matched.")
		return nil
	}

	for _, model := range models {
		printModelSummary(model)
	}
	return nil
}

func (o *OpenRouterCommand) billing(ctx context.Context, args []string) error {
	jsonOutput := hasFlag(args, "--json")
	credits, err := o.client.GetCredits(ctx)
	if err != nil {
		return fmt.Errorf("failed to fetch credits: %w", err)
	}
	if jsonOutput {
		return printJSON(credits)
	}

	remaining := credits.TotalCredits - credits.TotalUsage
	fmt.Println("\nOpenRouter Billing")
	fmt.Println(strings.Repeat("─", 60))
	fmt.Printf("Total credits: $%.4f\n", credits.TotalCredits)
	fmt.Printf("Total usage:   $%.4f\n", credits.TotalUsage)
	fmt.Printf("Remaining:     $%.4f\n", remaining)
	return nil
}

func (o *OpenRouterCommand) currentKey(ctx context.Context, args []string) error {
	key, err := o.client.GetCurrentKey(ctx)
	if err != nil {
		return fmt.Errorf("failed to fetch current key details: %w", err)
	}
	if hasFlag(args, "--json") {
		return printJSON(key)
	}

	fmt.Println("\nCurrent API Key")
	fmt.Println(strings.Repeat("─", 60))
	printKeySummary(*key, false)
	return nil
}

func (o *OpenRouterCommand) keys(ctx context.Context, args []string) error {
	includeDisabled := hasFlag(args, "--disabled") || hasFlag(args, "--include-disabled")
	keys, err := o.client.ListKeys(ctx, includeDisabled)
	if err != nil {
		return fmt.Errorf("failed to list API keys: %w", err)
	}
	if hasFlag(args, "--json") {
		return printJSON(keys)
	}

	fmt.Println("\nAPI Keys")
	fmt.Println(strings.Repeat("─", 60))
	if len(keys) == 0 {
		fmt.Println("No keys returned.")
		return nil
	}

	sort.Slice(keys, func(i, j int) bool {
		return keys[i].Name < keys[j].Name
	})
	for _, key := range keys {
		printKeySummary(key, true)
		fmt.Println()
	}
	return nil
}

func (o *OpenRouterCommand) activity(ctx context.Context, args []string) error {
	date, keyHash, jsonOutput, err := parseActivityOptions(args)
	if err != nil {
		return err
	}

	activity, err := o.client.GetActivity(ctx, date, keyHash)
	if err != nil {
		return fmt.Errorf("failed to fetch activity: %w", err)
	}
	if jsonOutput {
		return printJSON(activity)
	}

	fmt.Println("\nOpenRouter Activity")
	fmt.Println(strings.Repeat("─", 60))
	if len(activity) == 0 {
		fmt.Println("No activity returned.")
		return nil
	}

	sort.Slice(activity, func(i, j int) bool {
		if activity[i].Date == activity[j].Date {
			return activity[i].Usage > activity[j].Usage
		}
		return activity[i].Date > activity[j].Date
	})

	for _, item := range activity {
		fmt.Printf("%s  %-34s  %-14s  req=%d  cost=$%.6f  tokens=%d\n",
			item.Date,
			truncate(item.Model, 34),
			truncate(item.ProviderName, 14),
			item.Requests,
			item.Usage,
			item.PromptTokens+item.CompletionTokens+item.ReasoningTokens)
	}
	return nil
}

func (o *OpenRouterCommand) generation(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: /openrouter generation <generation-id> [--json]")
	}
	id := args[0]
	generation, err := o.client.GetGeneration(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to fetch generation metadata: %w", err)
	}
	if hasFlag(args[1:], "--json") {
		return printJSON(generation)
	}

	fmt.Println("\nGeneration")
	fmt.Println(strings.Repeat("─", 60))
	fmt.Printf("ID:          %s\n", generation.ID)
	fmt.Printf("Created:     %s\n", generation.CreatedAt)
	fmt.Printf("Model:       %s\n", generation.Model)
	fmt.Printf("Provider:    %s\n", generation.ProviderName)
	fmt.Printf("Finish:      %s\n", generation.FinishReason)
	fmt.Printf("Tokens:      prompt=%d completion=%d reasoning=%d\n",
		generation.TokensPrompt,
		generation.TokensCompletion,
		generation.NativeTokensReasoning)
	fmt.Printf("Cost:        $%.8f\n", generation.TotalCost)
	fmt.Printf("Latency:     %dms\n", generation.Latency)
	fmt.Printf("BYOK:        %t\n", generation.IsBYOK)
	fmt.Printf("Request ID:  %s\n", generation.RequestID)
	return nil
}

type modelOptions struct {
	filters    openrouter.ModelFilters
	limit      int
	freeOnly   bool
	jsonOutput bool
}

func parseModelOptions(args []string) (modelOptions, error) {
	options := modelOptions{limit: 40}
	queryTerms := make([]string, 0)

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--json":
			options.jsonOutput = true
		case arg == "--free":
			options.freeOnly = true
			zero := 0.0
			options.filters.MaxPrice = &zero
		case arg == "--zdr":
			options.filters.ZeroDataRetention = true
		case arg == "--sort":
			value, next, err := requireValue(args, i, arg)
			if err != nil {
				return options, err
			}
			options.filters.Sort = value
			i = next
		case strings.HasPrefix(arg, "--sort="):
			options.filters.Sort = strings.TrimPrefix(arg, "--sort=")
		case arg == "--provider" || arg == "--providers":
			value, next, err := requireValue(args, i, arg)
			if err != nil {
				return options, err
			}
			options.filters.Providers = value
			i = next
		case arg == "--param":
			value, next, err := requireValue(args, i, arg)
			if err != nil {
				return options, err
			}
			options.filters.SupportedParameters = value
			i = next
		case arg == "--input":
			value, next, err := requireValue(args, i, arg)
			if err != nil {
				return options, err
			}
			options.filters.InputModalities = value
			i = next
		case arg == "--output":
			value, next, err := requireValue(args, i, arg)
			if err != nil {
				return options, err
			}
			options.filters.OutputModalities = value
			i = next
		case arg == "--category":
			value, next, err := requireValue(args, i, arg)
			if err != nil {
				return options, err
			}
			options.filters.Category = value
			i = next
		case arg == "--arch":
			value, next, err := requireValue(args, i, arg)
			if err != nil {
				return options, err
			}
			options.filters.Architecture = value
			i = next
		case arg == "--region":
			value, next, err := requireValue(args, i, arg)
			if err != nil {
				return options, err
			}
			options.filters.Region = value
			i = next
		case arg == "--context":
			value, next, err := requireInt(args, i, arg)
			if err != nil {
				return options, err
			}
			options.filters.Context = value
			i = next
		case arg == "--limit":
			value, next, err := requireInt(args, i, arg)
			if err != nil {
				return options, err
			}
			options.limit = value
			i = next
		case arg == "--min-price":
			value, next, err := requireFloat(args, i, arg)
			if err != nil {
				return options, err
			}
			options.filters.MinPrice = &value
			i = next
		case arg == "--max-price":
			value, next, err := requireFloat(args, i, arg)
			if err != nil {
				return options, err
			}
			options.filters.MaxPrice = &value
			i = next
		case strings.HasPrefix(arg, "--"):
			return options, fmt.Errorf("unknown model flag: %s", arg)
		default:
			queryTerms = append(queryTerms, arg)
		}
	}

	options.filters.Query = strings.Join(queryTerms, " ")
	return options, nil
}

func parseActivityOptions(args []string) (string, string, bool, error) {
	var date string
	var keyHash string
	var jsonOutput bool

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--json":
			jsonOutput = true
		case "--date":
			value, next, err := requireValue(args, i, args[i])
			if err != nil {
				return "", "", false, err
			}
			date = value
			i = next
		case "--key":
			value, next, err := requireValue(args, i, args[i])
			if err != nil {
				return "", "", false, err
			}
			keyHash = value
			i = next
		default:
			return "", "", false, fmt.Errorf("unknown activity flag: %s", args[i])
		}
	}

	return date, keyHash, jsonOutput, nil
}

func printModelSummary(model openrouter.Model) {
	promptPrice := pricePerMillion(model.Pricing.Prompt)
	completionPrice := pricePerMillion(model.Pricing.Completion)

	fmt.Printf("%s\n", model.ID)
	if model.Name != "" && model.Name != model.ID {
		fmt.Printf("  %s\n", model.Name)
	}
	fmt.Printf("  context=%d  prompt=%s/M  completion=%s/M",
		model.ContextLength,
		formatPrice(promptPrice),
		formatPrice(completionPrice))

	if len(model.Architecture.InputModalities) > 0 || len(model.Architecture.OutputModalities) > 0 {
		fmt.Printf("  %s->%s",
			strings.Join(model.Architecture.InputModalities, ","),
			strings.Join(model.Architecture.OutputModalities, ","))
	}
	fmt.Println()

	if len(model.SupportedParams) > 0 {
		fmt.Printf("  params: %s\n", truncate(strings.Join(model.SupportedParams, ", "), 100))
	}
	if model.Description != "" {
		fmt.Printf("  %s\n", truncate(model.Description, 140))
	}
	fmt.Println()
}

func printKeySummary(key openrouter.APIKeyInfo, includeHash bool) {
	name := key.Name
	if name == "" {
		name = key.Label
	}
	if name == "" {
		name = "(unnamed key)"
	}

	fmt.Printf("%s\n", name)
	if includeHash && key.Hash != "" {
		fmt.Printf("  hash: %s\n", key.Hash)
	}
	fmt.Printf("  usage: daily=$%.4f weekly=$%.4f monthly=$%.4f total=$%.4f\n",
		key.UsageDaily, key.UsageWeekly, key.UsageMonthly, key.Usage)
	if key.Limit > 0 || key.LimitRemaining > 0 {
		fmt.Printf("  limit: $%.4f remaining=$%.4f reset=%s\n", key.Limit, key.LimitRemaining, emptyDash(key.LimitReset))
	}
	fmt.Printf("  management=%t free_tier=%t disabled=%t\n", key.IsManagementKey, key.IsFreeTier, key.Disabled)
	if key.ExpiresAt != "" {
		fmt.Printf("  expires: %s\n", key.ExpiresAt)
	}
}

func filterFreeModels(models []openrouter.Model) []openrouter.Model {
	free := make([]openrouter.Model, 0)
	for _, model := range models {
		if pricePerMillion(model.Pricing.Prompt) == 0 && pricePerMillion(model.Pricing.Completion) == 0 {
			free = append(free, model)
		}
	}
	return free
}

func pricePerMillion(value string) float64 {
	price, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0
	}
	return price * 1000000
}

func formatPrice(price float64) string {
	if price == 0 {
		return "free"
	}
	if price < 0.01 {
		return fmt.Sprintf("$%.4f", price)
	}
	return fmt.Sprintf("$%.2f", price)
}

func requireValue(args []string, index int, flag string) (string, int, error) {
	if index+1 >= len(args) || strings.HasPrefix(args[index+1], "--") {
		return "", index, fmt.Errorf("%s requires a value", flag)
	}
	return args[index+1], index + 1, nil
}

func requireInt(args []string, index int, flag string) (int, int, error) {
	value, next, err := requireValue(args, index, flag)
	if err != nil {
		return 0, index, err
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, index, fmt.Errorf("%s must be an integer", flag)
	}
	return parsed, next, nil
}

func requireFloat(args []string, index int, flag string) (float64, int, error) {
	value, next, err := requireValue(args, index, flag)
	if err != nil {
		return 0, index, err
	}
	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0, index, fmt.Errorf("%s must be a number", flag)
	}
	return parsed, next, nil
}

func hasFlag(args []string, flag string) bool {
	for _, arg := range args {
		if arg == flag {
			return true
		}
	}
	return false
}

func printJSON(value interface{}) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %w", err)
	}
	fmt.Println(string(data))
	return nil
}

func truncate(value string, max int) string {
	if len(value) <= max {
		return value
	}
	if max <= 3 {
		return value[:max]
	}
	return value[:max-3] + "..."
}

func emptyDash(value string) string {
	if value == "" {
		return "-"
	}
	return value
}
