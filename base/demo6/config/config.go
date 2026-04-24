package config

import "fmt"

type configInterface interface {
	Check() error
}

type CommonConfig struct {
	Id         int   `yaml:"id"`
	CreateTime int64 `yaml:"create_time"`
}

type UserConfig struct {
	CommonConfig `yaml:"-,omitempty"`
	Name         string `yaml:"name"`
	Age          int    `yaml:"age"`
}

func (c *UserConfig) Check() error {
	if c.Name == "" {
		return fmt.Errorf("name is empty")
	}
	return nil
}
