package main

import (
	"fmt"

	"github.com/V-H-R-Oliveira/genetic-algorithm/engine"
	"github.com/V-H-R-Oliveira/genetic-algorithm/tasks"
)

func main() {
	task := tasks.NewCombination(300) // n-char combination
	solution := engine.Run(task)
	fmt.Println("Best solution:", string(solution.Candidate), solution.Distance)
}
