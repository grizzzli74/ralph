package agentkit

import (
	"encoding/json"
	"fmt"
	"os"
)

// Config соответствует agent-prompt-kit.config.json (см. config/agent-prompt-kit.schema.json).
type Config struct {
	Schema         string                       `json:"$schema,omitempty"`
	Version        int                          `json:"version"`
	AgentWorkDir   string                       `json:"agent_work_dir"`
	DefaultPackage string                       `json:"default_package"`
	Packages       map[string]ConfigPackageMeta `json:"packages"`
}

// ConfigPackageMeta описывает один пакет в конфиге.
type ConfigPackageMeta struct {
	StackID string `json:"stack_id"`
}

// LoadConfig читает и парсит JSON конфигурации.
func LoadConfig(path string) (*Config, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("чтение конфига: %w", err)
	}
	var c Config
	if err := json.Unmarshal(raw, &c); err != nil {
		return nil, fmt.Errorf("разбор JSON: %w", err)
	}
	if c.Version != 1 {
		return nil, fmt.Errorf("ожидалась version: 1, получено %d", c.Version)
	}
	if c.AgentWorkDir == "" {
		return nil, fmt.Errorf("пустое поле agent_work_dir")
	}
	if c.DefaultPackage == "" {
		return nil, fmt.Errorf("пустое поле default_package")
	}
	if len(c.Packages) == 0 {
		return nil, fmt.Errorf("нет ни одного пакета в packages")
	}
	return &c, nil
}

// ConfigPath возвращает путь к agent-prompt-kit.config.json в корне репозитория.
func ConfigPath(repoRoot string) string {
	return joinNoClean(repoRoot, "agent-prompt-kit.config.json")
}

// SaveConfig записывает конфиг в JSON (0644).
func SaveConfig(path string, c *Config) error {
	raw, err := json.MarshalIndent(c, "", "    ")
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}
	if err := os.WriteFile(path, append(raw, '\n'), 0o644); err != nil {
		return fmt.Errorf("запись %s: %w", path, err)
	}
	return nil
}
