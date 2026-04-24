package config

import (
	"fmt"
	"github.com/goccy/go-yaml"
	"os"
)

func Parse(path string, cfg configInterface) error {
	if path == "" {
		return fmt.Errorf("path is empty! ")
	} else if err := loadFile(path, cfg); err != nil {
		return err
	}
	return cfg.Check()
}

func loadFile(path string, cfg configInterface) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	} else if err := yaml.Unmarshal(data, cfg); err != nil {
		return err
	}
	return nil
}
