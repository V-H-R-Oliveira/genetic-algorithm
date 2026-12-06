package main

import (
	"github.com/V-H-R-Oliveira/genetic-algorithm/engine"
	"github.com/V-H-R-Oliveira/genetic-algorithm/tasks"
)

func main() {
	task := tasks.NewCombination(300) // n-char combination
	engine.Run(task)
}
