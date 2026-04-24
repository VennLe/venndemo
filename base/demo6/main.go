package main

import (
	"Demo1/base/demo6/config"
	"Demo1/base/demo6/utils"
	"fmt"
	"os"
)

var (
	userConfig = &config.UserConfig{}
)

func ParseConfig(path string) *config.UserConfig {
	if err := config.Parse(path, userConfig); err != nil {
		utils.Exit(err)
	}
	return userConfig
}

func main() {
	// 获取当前工作目录
	wd, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	fmt.Printf("当前工作目录: %s\n", wd)
	a := ParseConfig("./base/demo6/config/user_config.yaml")
	fmt.Printf("%v", *a)
}
