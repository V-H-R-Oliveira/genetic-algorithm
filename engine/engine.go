package engine

import (
	"fmt"
	"sync"
	"time"
)

type WorkerResponse[T any] struct {
	Candidate T
	Distance  int
}

// a memetic worker that mutates, evaluates and updates a candidate and returns the best mutation
func worker[T any](task Problem[T], candidate T) <-chan WorkerResponse[T] {
	response := make(chan WorkerResponse[T])

	go func() {
		defer close(response)

		cycles := 100
		totalDistance := task.Fitness(candidate)
		bestCandidate := task.Clone(candidate)
		candidateCopy := task.Clone(candidate)

		for cycle := 0; cycle < cycles && !task.Satisfy(WorkerResponse[T]{Candidate: bestCandidate, Distance: totalDistance}); cycle++ {
			mutatedCandidate := task.Mutate(candidateCopy)
			mutationDistance := task.Fitness(mutatedCandidate)

			if task.IsBetter(mutationDistance, totalDistance) {
				totalDistance = mutationDistance
				task.Copy(bestCandidate, mutatedCandidate)
			} else {
				task.Copy(candidateCopy, bestCandidate)
			}
		}

		response <- WorkerResponse[T]{
			Candidate: bestCandidate,
			Distance:  totalDistance,
		}
	}()

	return response
}

func merge[T any](outputs ...<-chan WorkerResponse[T]) <-chan WorkerResponse[T] {
	out := make(chan WorkerResponse[T])

	var wg sync.WaitGroup

	for _, c := range outputs {
		wg.Go(func() {
			for val := range c {
				out <- val
			}
		})
	}

	go func() {
		defer close(out)
		wg.Wait()
	}()

	return out
}

func Run[T any](task Problem[T]) WorkerResponse[T] {
	const populationSize = 50
	const iterations = 1000

	candidates := make([]T, populationSize)

	for i := range populationSize {
		candidates[i] = task.RandomCandidate()
	}

	workers := make([]<-chan WorkerResponse[T], populationSize)
	results := make([]WorkerResponse[T], populationSize)

	fmt.Println("Starting the new task")

	start := time.Now()

	for iteration := range iterations {
		for i, candidate := range candidates {
			workers[i] = worker(task, candidate)
		}

		i := 0

		for result := range merge(workers...) {
			results[i] = result
			i++
		}

		task.SortCandidates(results)

		if task.Satisfy(results[0]) {
			fmt.Printf("Found a satisfying solution with %d iterations", iteration+1)
			break
		}

		candidates = task.Evolve(results)
	}

	fmt.Printf("The best solution took %v\n", time.Since(start))
	return results[0]
}
