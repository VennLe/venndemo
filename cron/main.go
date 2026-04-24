package main

import (
	"fmt"
	"github.com/robfig/cron/v3"
	"time"
)

type MyJob struct {
	Name string
}

func (m MyJob) Run() {
	fmt.Printf("%s just do a great job\n", m.Name)
}

func main() {
	c := cron.New(cron.WithSeconds(), cron.WithLocation(time.Local))
	job := MyJob{"leo"}
	c.AddJob("0 0 * * * *", job)
	c.Start()
	select {}
}
