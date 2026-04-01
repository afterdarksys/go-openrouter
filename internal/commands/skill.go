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

type SkillCommand struct {
	config *config.Config
	client *openrouter.Client
}

func NewSkillCommand(cfg *config.Config, client *openrouter.Client) *SkillCommand {
	return &SkillCommand{
		config: cfg,
		client: client,
	}
}

func (s *SkillCommand) Execute(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return s.showMenu(ctx)
	}

	switch args[0] {
	case "list":
		return s.listSkills()
	case "add", "create":
		return s.addSkill(ctx, args[1:])
	case "remove", "delete":
		return s.removeSkill(args[1:])
	case "run", "execute":
		return s.runSkill(ctx, args[1:])
	case "test":
		return s.testSkill(ctx, args[1:])
	case "export":
		return s.exportSkills()
	case "import":
		return s.importSkills(args[1:])
	default:
		return fmt.Errorf("unknown subcommand: %s", args[0])
	}
}

func (s *SkillCommand) showMenu(ctx context.Context) error {
	fmt.Println("\n╔════════════════════════════════════════════════════════════╗")
	fmt.Println("║                    Skill Toolkit                           ║")
	fmt.Println("╚════════════════════════════════════════════════════════════╝")
	fmt.Println()

	skillCount := len(s.config.Skills)
	fmt.Printf("Configured Skills: %d\n\n", skillCount)

	fmt.Println("Available actions:")
	fmt.Println("  1. List all skills")
	fmt.Println("  2. Create new skill")
	fmt.Println("  3. Run a skill")
	if skillCount > 0 {
		fmt.Println("  4. Test a skill")
		fmt.Println("  5. Delete a skill")
		fmt.Println("  6. Export skills")
	}
	fmt.Println("  7. Import skills")
	fmt.Println()
	fmt.Print("Select an action (or 'back' to return): ")

	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		return fmt.Errorf("failed to read input")
	}

	choice := strings.TrimSpace(scanner.Text())
	switch choice {
	case "1":
		return s.listSkills()
	case "2":
		return s.addSkill(ctx, nil)
	case "3":
		return s.runSkill(ctx, nil)
	case "4":
		if skillCount > 0 {
			return s.testSkill(ctx, nil)
		}
		return fmt.Errorf("invalid choice")
	case "5":
		if skillCount > 0 {
			return s.removeSkill(nil)
		}
		return fmt.Errorf("invalid choice")
	case "6":
		if skillCount > 0 {
			return s.exportSkills()
		}
		return fmt.Errorf("invalid choice")
	case "7":
		return s.importSkills(nil)
	case "back":
		return nil
	default:
		return fmt.Errorf("invalid choice")
	}
}

func (s *SkillCommand) listSkills() error {
	fmt.Println("\n╔════════════════════════════════════════════════════════════╗")
	fmt.Println("║                    Configured Skills                      ║")
	fmt.Println("╚════════════════════════════════════════════════════════════╝\n")

	if len(s.config.Skills) == 0 {
		fmt.Println("No skills configured.")
		fmt.Println("\nTip: Use '/skill add' to create your first skill!")
		return nil
	}

	for name, prompt := range s.config.Skills {
		fmt.Printf("▸ %s\n", name)
		if len(prompt) > 100 {
			fmt.Printf("  %s...\n", prompt[:100])
		} else {
			fmt.Printf("  %s\n", prompt)
		}
		fmt.Println()
	}

	return nil
}

func (s *SkillCommand) addSkill(ctx context.Context, args []string) error {
	scanner := bufio.NewScanner(os.Stdin)
	var name, prompt string

	if len(args) >= 2 {
		name = args[0]
		prompt = strings.Join(args[1:], " ")
	} else {
		fmt.Print("\nSkill name: ")
		if !scanner.Scan() {
			return fmt.Errorf("failed to read skill name")
		}
		name = strings.TrimSpace(scanner.Text())

		fmt.Print("Skill prompt/description: ")
		if !scanner.Scan() {
			return fmt.Errorf("failed to read skill prompt")
		}
		prompt = strings.TrimSpace(scanner.Text())
	}

	if name == "" || prompt == "" {
		return fmt.Errorf("skill name and prompt cannot be empty")
	}

	// Check if skill already exists
	if _, exists := s.config.Skills[name]; exists {
		fmt.Printf("\n⚠ Skill '%s' already exists.\n", name)
		fmt.Print("Overwrite? (y/N): ")
		if scanner.Scan() {
			response := strings.ToLower(strings.TrimSpace(scanner.Text()))
			if response != "y" && response != "yes" {
				fmt.Println("Cancelled.")
				return nil
			}
		}
	}

	s.config.Skills[name] = prompt
	if err := s.config.Save(); err != nil {
		return fmt.Errorf("failed to save skill: %w", err)
	}

	fmt.Printf("\n✓ Skill '%s' created successfully!\n", name)
	return nil
}

func (s *SkillCommand) removeSkill(args []string) error {
	var name string
	scanner := bufio.NewScanner(os.Stdin)

	if len(args) > 0 {
		name = args[0]
	} else {
		if len(s.config.Skills) == 0 {
			return fmt.Errorf("no skills configured")
		}

		fmt.Println("\nAvailable skills:")
		for skillName := range s.config.Skills {
			fmt.Printf("  - %s\n", skillName)
		}
		fmt.Print("\nSkill name to delete: ")
		if !scanner.Scan() {
			return fmt.Errorf("failed to read skill name")
		}
		name = strings.TrimSpace(scanner.Text())
	}

	if _, exists := s.config.Skills[name]; !exists {
		return fmt.Errorf("skill '%s' not found", name)
	}

	fmt.Printf("\nAre you sure you want to delete skill '%s'? (y/N): ", name)
	if scanner.Scan() {
		response := strings.ToLower(strings.TrimSpace(scanner.Text()))
		if response != "y" && response != "yes" {
			fmt.Println("Cancelled.")
			return nil
		}
	}

	delete(s.config.Skills, name)
	if err := s.config.Save(); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	fmt.Printf("✓ Skill '%s' deleted successfully!\n", name)
	return nil
}

func (s *SkillCommand) runSkill(ctx context.Context, args []string) error {
	var skillName, input string
	scanner := bufio.NewScanner(os.Stdin)

	if len(args) >= 2 {
		skillName = args[0]
		input = strings.Join(args[1:], " ")
	} else {
		if len(s.config.Skills) == 0 {
			return fmt.Errorf("no skills configured")
		}

		fmt.Println("\nAvailable skills:")
		for name := range s.config.Skills {
			fmt.Printf("  - %s\n", name)
		}
		fmt.Print("\nSkill to run: ")
		if !scanner.Scan() {
			return fmt.Errorf("failed to read skill name")
		}
		skillName = strings.TrimSpace(scanner.Text())

		fmt.Print("Input: ")
		if !scanner.Scan() {
			return fmt.Errorf("failed to read input")
		}
		input = strings.TrimSpace(scanner.Text())
	}

	prompt, exists := s.config.Skills[skillName]
	if !exists {
		return fmt.Errorf("skill '%s' not found", skillName)
	}

	skill := &openrouter.Skill{
		Name:   skillName,
		Prompt: prompt,
	}

	fmt.Printf("\nExecuting skill '%s'...\n", skillName)
	resp, err := s.client.ExecuteSkill(ctx, skill, input)
	if err != nil {
		return fmt.Errorf("failed to execute skill: %w", err)
	}

	fmt.Println("\n" + strings.Repeat("─", 60))
	fmt.Println(resp.Output)
	fmt.Println(strings.Repeat("─", 60))
	fmt.Printf("\nTokens used: %d | Model: %s\n", resp.TokensUsed, resp.Model)

	return nil
}

func (s *SkillCommand) testSkill(ctx context.Context, args []string) error {
	var skillName string
	scanner := bufio.NewScanner(os.Stdin)

	if len(args) > 0 {
		skillName = args[0]
	} else {
		if len(s.config.Skills) == 0 {
			return fmt.Errorf("no skills configured")
		}

		fmt.Println("\nAvailable skills:")
		for name := range s.config.Skills {
			fmt.Printf("  - %s\n", name)
		}
		fmt.Print("\nSkill to test: ")
		if !scanner.Scan() {
			return fmt.Errorf("failed to read skill name")
		}
		skillName = strings.TrimSpace(scanner.Text())
	}

	prompt, exists := s.config.Skills[skillName]
	if !exists {
		return fmt.Errorf("skill '%s' not found", skillName)
	}

	skill := &openrouter.Skill{
		Name:   skillName,
		Prompt: prompt,
	}

	fmt.Printf("\nTesting skill '%s'...\n", skillName)
	if err := s.client.ValidateSkill(ctx, skill); err != nil {
		fmt.Println("✗ Skill validation failed:", err)
		return err
	}

	fmt.Println("✓ Skill is valid and working!")
	return nil
}

func (s *SkillCommand) exportSkills() error {
	if len(s.config.Skills) == 0 {
		return fmt.Errorf("no skills to export")
	}

	fmt.Println("\n╔════════════════════════════════════════════════════════════╗")
	fmt.Println("║                    Export Skills                           ║")
	fmt.Println("╚════════════════════════════════════════════════════════════╝\n")

	for name, prompt := range s.config.Skills {
		fmt.Printf("# %s\n", name)
		fmt.Printf("%s\n\n", prompt)
	}

	fmt.Printf("Exported %d skill(s)\n", len(s.config.Skills))
	return nil
}

func (s *SkillCommand) importSkills(args []string) error {
	fmt.Println("\n╔════════════════════════════════════════════════════════════╗")
	fmt.Println("║                    Import Skills                           ║")
	fmt.Println("╚════════════════════════════════════════════════════════════╝\n")
	fmt.Println("Feature coming soon!")
	fmt.Println("Supported formats: JSON, YAML, plain text")
	return nil
}
