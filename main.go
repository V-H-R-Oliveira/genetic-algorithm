package main

import (
	"fmt"

	"github.com/V-H-R-Oliveira/genetic-algorithm/engine"
	"github.com/V-H-R-Oliveira/genetic-algorithm/tasks"
)

func runCombinationTask() {
	const combinationSize = 300
	fmt.Printf("Trying to find a perfect solution to a %d-size sequence\n", combinationSize)
	task := tasks.NewCombination(combinationSize) // n-char combination
	solution := engine.Run(task)
	task.Print(solution)
}

func runKnapsack() {
	const maxCapacity = 5
	const items = 50
	fmt.Printf("Trying to find the best solution for the knapsack problem using %d items and set the max capacity to %d kg\n", items, maxCapacity)
	task := tasks.NewKnapsack(items, maxCapacity)
	solution := engine.Run(task)
	task.Print(solution)
}

func main() {
	runCombinationTask()
	runKnapsack()
}
