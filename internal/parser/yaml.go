package parser

import (
	"io/ioutil"
	"os"

	"gopkg.in/yaml.v3"
)

// LoadConfig reads and parses a YAML config file
func LoadConfig(path string) (*Config, error) {
	data, err := ioutil.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	// Apply global defaults to commands
	for _, cmd := range cfg.Commands {
		if cmd.Shell == "" && cfg.Shell != "" {
			cmd.Shell = cfg.Shell
		}
		if cmd.WorkDir == "" && cfg.WorkDir != "" {
			cmd.WorkDir = cfg.WorkDir
		}
		// Merge global env into command env
		if cfg.Env != nil {
			if cmd.Env == nil {
				cmd.Env = make(map[string]string)
			}
			for k, v := range cfg.Env {
				if _, exists := cmd.Env[k]; !exists {
					cmd.Env[k] = v
				}
			}
		}
	}

	return &cfg, nil
}

// LoadEnvFile loads environment variables from a YAML file
func LoadEnvFile(path string) (map[string]string, error) {
	data, err := ioutil.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var envMap struct {
		Env map[string]string `yaml:"env"`
	}
	if err := yaml.Unmarshal(data, &envMap); err != nil {
		return nil, err
	}

	return envMap.Env, nil
}

// SaveConfig writes a Config to a YAML file
func SaveConfig(path string, cfg *Config) error {
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}
	return ioutil.WriteFile(path, data, 0644)
}
