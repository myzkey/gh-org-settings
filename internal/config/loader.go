package config

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/myzkey/gh-org-settings/internal/errors"
	"github.com/myzkey/gh-org-settings/internal/logger"
	"gopkg.in/yaml.v3"
)

const (
	DefaultConfigDir  = ".github/org-settings"
	DefaultConfigFile = ".github/org-settings.yaml"
)

// LoadConfig loads configuration from the specified path
func LoadConfig(configPath string) (*Config, error) {
	logger.Debug("Loading configuration from: %s", configPath)

	info, err := os.Stat(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, errors.NewConfigError(configPath, "file not found", errors.ErrConfigNotFound)
		}
		return nil, errors.NewConfigError(configPath, "failed to stat file", err)
	}

	var config *Config
	if info.IsDir() {
		config, err = loadFromDirectory(configPath)
	} else {
		config, err = loadFromFile(configPath)
	}

	if err != nil {
		return nil, err
	}

	// Process extends
	if len(config.Extends) > 0 {
		config, err = processExtends(config, configPath, make(map[string]bool))
		if err != nil {
			return nil, err
		}
	}

	return config, nil
}

// FindConfig finds configuration in default locations
func FindConfig() (string, error) {
	// Check for directory-based config
	if info, err := os.Stat(DefaultConfigDir); err == nil && info.IsDir() {
		return DefaultConfigDir, nil
	}

	// Check for file-based config
	if _, err := os.Stat(DefaultConfigFile); err == nil {
		return DefaultConfigFile, nil
	}

	return "", errors.ErrConfigNotFound
}

func loadFromFile(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, errors.NewConfigError(path, "failed to read file", err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, errors.NewConfigError(path, "failed to parse YAML", err)
	}

	return &config, nil
}

func loadFromDirectory(dir string) (*Config, error) {
	config := &Config{}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, errors.NewConfigError(dir, "failed to read directory", err)
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()
		if !strings.HasSuffix(name, ".yaml") && !strings.HasSuffix(name, ".yml") {
			continue
		}

		path := filepath.Join(dir, name)
		partialConfig, err := loadFromFile(path)
		if err != nil {
			return nil, err
		}

		config = mergeConfig(config, partialConfig)
	}

	return config, nil
}

func processExtends(config *Config, basePath string, visited map[string]bool) (*Config, error) {
	baseConfig := &Config{}

	for _, extendPath := range config.Extends {
		if visited[extendPath] {
			return nil, errors.NewConfigError(basePath, fmt.Sprintf("circular dependency detected: %s", extendPath), nil)
		}
		visited[extendPath] = true

		var extConfig *Config
		var err error

		if strings.HasPrefix(extendPath, "http://") || strings.HasPrefix(extendPath, "https://") {
			extConfig, err = loadFromURL(extendPath)
		} else {
			// Resolve relative path
			if !filepath.IsAbs(extendPath) {
				extendPath = filepath.Join(filepath.Dir(basePath), extendPath)
			}
			extConfig, err = loadFromFile(extendPath)
		}

		if err != nil {
			return nil, errors.NewConfigError(basePath, fmt.Sprintf("failed to load extended config: %s", extendPath), err)
		}

		// Recursively process extends
		if len(extConfig.Extends) > 0 {
			extConfig, err = processExtends(extConfig, extendPath, visited)
			if err != nil {
				return nil, err
			}
		}

		baseConfig = mergeConfig(baseConfig, extConfig)
	}

	// Merge current config on top of extended configs
	result := mergeConfig(baseConfig, config)
	result.Extends = nil // Clear extends after processing

	return result, nil
}

func loadFromURL(url string) (*Config, error) {
	logger.Debug("Loading configuration from URL: %s", url)

	resp, err := http.Get(url)
	if err != nil {
		return nil, errors.NewConfigError(url, "failed to fetch URL", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, errors.NewConfigError(url, fmt.Sprintf("HTTP %d", resp.StatusCode), nil)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, errors.NewConfigError(url, "failed to read response body", err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, errors.NewConfigError(url, "failed to parse YAML", err)
	}

	return &config, nil
}

// SaveConfig saves configuration to a file
func SaveConfig(config *Config, path string) error {
	data, err := yaml.Marshal(config)
	if err != nil {
		return errors.NewConfigError(path, "failed to marshal config", err)
	}

	// Ensure directory exists
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return errors.NewConfigError(path, "failed to create directory", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return errors.NewConfigError(path, "failed to write file", err)
	}

	return nil
}
