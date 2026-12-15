package main

import (
	"fmt"

	"github.com/V-H-R-Oliveira/genetic-algorithm/engine"
	"github.com/V-H-R-Oliveira/genetic-algorithm/tasks"
)

func runCombinationTask() {
	const combinationSize = 300
	fmt.Printf("Trying to find a perfect solution to a %d-size sequence\n", combinationSize)
	task := tasks.NewCombination(combinationSize)
	solution := engine.Run(task)
	task.Print(solution)
}

func runKnapsack() {
	const maxCapacity = 5
	const items = 50
	fmt.Printf("Trying to find the best solution for the knapsack problem using %d items and max capacity of %d kg\n", items, maxCapacity)
	task := tasks.NewKnapsack(items, maxCapacity)
	solution := engine.Run(task)
	task.Print(solution)
}

func runTsp() {
	const cities = 100
	fmt.Printf("Trying to find the shortest path for the travel salesman problem using %d cities\n", cities)
	task := tasks.NewTsp(cities)
	solution := engine.Run(task)
	task.Print(solution)
}

func runMastermind() {
	const keySize = 500
	fmt.Println("Trying to find the mastermind puzzle solution using a key size of", keySize, "bytes")
	task := tasks.NewMastermind(keySize)
	solution := engine.Run(task)
	task.Print(solution)
}

func main() {
	runMastermind()
	runCombinationTask()
	runKnapsack()
	runTsp()
}
