package main

import (
	"Demo1/yaml/handler"
	"log"
	"os"
)

func main() {

	log.SetOutput(os.Stdout)
	err := handler.CreateYamlFile()
	if err != nil {
		panic(err)
	}
}
