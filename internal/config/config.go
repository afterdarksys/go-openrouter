package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	APIKey              string            `json:"api_key"`
	DefaultModel        string            `json:"default_model"`
	ConversationHistory []Message         `json:"-"`
	Skills              map[string]string `json:"skills,omitempty"`
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

func getConfigPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	configDir := filepath.Join(home, ".config", "openrouter-chatbot")
	if err := os.MkdirAll(configDir, 0700); err != nil {
		return "", err
	}
	return filepath.Join(configDir, "config.json"), nil
}

func Load() (*Config, error) {
	configPath, err := getConfigPath()
	if err != nil {
		return nil, fmt.Errorf("failed to get config path: %w", err)
	}

	// Check if config exists
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		// Try to read from local file first
		if apiKey, err := readLocalAPIKey(); err == nil {
			cfg := &Config{
				APIKey:       apiKey,
				DefaultModel: "anthropic/claude-3.5-sonnet",
				Skills:       make(map[string]string),
			}
			if err := cfg.Save(); err != nil {
				return nil, err
			}
			return cfg, nil
		}

		// Create default config
		cfg := &Config{
			DefaultModel: "anthropic/claude-3.5-sonnet",
			Skills:       make(map[string]string),
		}
		return cfg, nil
	}

	// Load existing config
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	if cfg.Skills == nil {
		cfg.Skills = make(map[string]string)
	}
	if strings.TrimSpace(cfg.DefaultModel) == "" {
		cfg.DefaultModel = "anthropic/claude-3.5-sonnet"
	}

	cfg.ConversationHistory = make([]Message, 0)

	return &cfg, nil
}

func readLocalAPIKey() (string, error) {
	data, err := os.ReadFile("openrouter_api")
	if err != nil {
		return "", err
	}
	apiKey := strings.TrimSpace(string(data))
	if apiKey == "" {
		return "", fmt.Errorf("local API key file is empty")
	}
	return apiKey, nil
}

func (c *Config) Save() error {
	configPath, err := getConfigPath()
	if err != nil {
		return fmt.Errorf("failed to get config path: %w", err)
	}

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(configPath, data, 0600); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	return nil
}

func (c *Config) SetAPIKey(key string) error {
	c.APIKey = strings.TrimSpace(key)
	return c.Save()
}

func (c *Config) GetAPIKey() string {
	return c.APIKey
}

func (c *Config) AddMessage(role, content string) {
	c.ConversationHistory = append(c.ConversationHistory, Message{
		Role:    role,
		Content: content,
	})
}

func (c *Config) ClearHistory() {
	c.ConversationHistory = make([]Message, 0)
}
