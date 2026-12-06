package main

import (
	"cmp"
	"fmt"
	"math/rand/v2"
	"slices"
	"sync"
	"time"
)

type Operation int

const (
	INCR Operation = iota
	DECR
	totalOps // acts like a counter
)

type WorkerResponse struct {
	Candidate []int
	Distance  int
}

func (o Operation) String() string {
	switch o {
	case INCR:
		return "INCREMENT"
	case DECR:
		return "DECREMENT"
	}

	return "UNKNOWN"
}

// fitness function that returns the distance between the mutated digit and the expected digit
func distance(digit, expectedDigit int) int {
	if digit > expectedDigit {
		return digit - expectedDigit
	}

	return expectedDigit - digit
}

// performs a mutation
func mutate(digit int, operation Operation) int {
	switch operation {
	case INCR:
		res := digit + 1

		if res > 9 {
			return 0 // circular operation
		}

		return res
	case DECR:
		res := digit - 1

		if res < 0 {
			return 9
		}

		return res
	}

	return digit
}

// get a random index excluding the ones whose distance is 0
func getRandomIndex(size int, ignore map[int]bool) int {
	// should never hang because the check is made outside

	for {
		idx := rand.IntN(size)

		if _, ok := ignore[idx]; !ok {
			return idx
		}
	}
}

// a memetic worker that mutates, evaluates and updates a candidate and returns the best mutation
func worker(candidate, expected []int) <-chan WorkerResponse {
	response := make(chan WorkerResponse)

	go func() {
		defer close(response)

		cycles := 100
		totalDistance := 0
		seen := make(map[int]bool, len(candidate)) // works like a set for indexes

		for i, digit := range candidate {
			distance := distance(digit, expected[i])

			if distance == 0 {
				seen[i] = true
			}

			totalDistance += distance
		}

		bestCandidate := slices.Clone(candidate)

		for cycle := 0; cycle < cycles && totalDistance != 0 && len(seen) != len(candidate); cycle++ {
			randomIdx := getRandomIndex(len(candidate), seen)
			randomDigit := candidate[randomIdx]
			expectedDigit := expected[randomIdx]
			randomMutation := Operation(rand.IntN(int(totalOps)))

			initialDistance := distance(randomDigit, expectedDigit)
			mutation := mutate(randomDigit, randomMutation)
			mutationDistance := distance(mutation, expectedDigit)

			if mutationDistance < initialDistance {
				candidate[randomIdx] = mutation
				totalDistance = totalDistance - initialDistance + mutationDistance
				bestCandidate = slices.Clone(candidate)

				if mutationDistance == 0 {
					seen[randomIdx] = true
				}
			}
		}

		response <- WorkerResponse{
			Candidate: bestCandidate,
			Distance:  totalDistance,
		}
	}()

	return response
}

func merge(outputs ...<-chan WorkerResponse) <-chan WorkerResponse {
	out := make(chan WorkerResponse)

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

func uniformCrossover(fathers [][]int) []int {
	candidate := make([]int, len(fathers[0]))

	for i := range len(candidate) {
		randomFatherIdx := rand.IntN(len(fathers))
		randomFather := fathers[randomFatherIdx]
		candidate[i] = randomFather[i]
	}

	return candidate
}

func generateRandomCandidate(size int) []int {
	candidate := make([]int, size)

	for i := range size {
		candidate[i] = rand.IntN(10)
	}

	return candidate
}

func crossover(results []WorkerResponse, combinationSize int) [][]int {
	size := len(results)
	candidates := [][]int{}

	elitism := int(0.05 * float64(size)) // 5% from elitsm
	random := int(0.05 * float64(size))  // 5% from random
	crossover := size - elitism - random

	for i := range elitism {
		candidates = append(candidates, results[i].Candidate)
	}

	fathersAmount := max(1, int(0.1*float64(size))) // top 10% are fathers
	fathers := [][]int{}

	for i := range fathersAmount {
		fathers = append(fathers, results[i].Candidate)
	}

	for range crossover {
		candidate := uniformCrossover(fathers)
		candidates = append(candidates, candidate)
	}

	for range random {
		candidate := generateRandomCandidate(combinationSize)
		candidates = append(candidates, candidate)
	}

	rand.Shuffle(len(candidates), func(i, j int) {
		candidates[i], candidates[j] = candidates[j], candidates[i]
	})

	return candidates
}

func main() {
	const passwordDigits = 100
	const populationSize = 50
	const iterations = 1000

	expected := generateRandomCandidate(passwordDigits)
	candidates := make([][]int, populationSize)

	for i := range populationSize {
		candidates[i] = generateRandomCandidate(passwordDigits)
	}

	workers := make([]<-chan WorkerResponse, populationSize)
	results := make([]WorkerResponse, populationSize)

	start := time.Now()

	fmt.Println("Searching for a perfect solution for the password:", expected)

	for iteration := range iterations {
		for i, candidate := range candidates {
			workers[i] = worker(candidate, expected)
		}

		i := 0

		for result := range merge(workers...) {
			results[i] = result
			i++
		}

		slices.SortFunc(results, func(a, b WorkerResponse) int {
			return cmp.Compare(a.Distance, b.Distance)
		})

		if results[0].Distance == 0 {
			fmt.Println("Found the solution", results[0].Candidate, "in", time.Since(start), "at", iteration+1, "iteration")
			return
		}

		candidates = crossover(results, passwordDigits)
	}

	fmt.Println("The algorithm did not find a perfect solution.")
}
