package handler

import (
	"Demo1/yaml/config"
	"github.com/goccy/go-yaml"
	"os"
)

func ReadYamlFile() config.Config {
	fileData, err := os.ReadFile("yaml/config/config.yaml")
	if err != nil {
		panic(err)
	}
	var cf config.Config
	err = yaml.Unmarshal(fileData, &cf)
	if err != nil {
		panic(err)
	}
	return cf
}

func CreateYamlFile() error {
	cf := config.Config{
		UserName: "zhangsan",
		Password: "123456",
		User: config.User{
			Name: "lisi",
			Age:  18,
		},
	}
	data, err := yaml.Marshal(&cf)
	if err != nil {
		return err
	}
	err = os.WriteFile("yaml/config/config.yaml", data, 0644)
	if err != nil {
		return err
	}
	return nil
}
