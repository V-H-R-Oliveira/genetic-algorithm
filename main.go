package main

import (
	"cmp"
	"fmt"
	"math/rand/v2"
	"slices"
	"sync"
	"time"
)

const MIN_CHAR_CODE = 33
const MAX_CHAR_CODE = 126

type Operation int

const (
	INCR Operation = iota
	DECR
	totalOps // acts like a counter
)

type WorkerResponse struct {
	Candidate []byte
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
func distance(char, expectedChar byte) int {
	if char < expectedChar {
		return int(expectedChar - char)
	}

	return int(char - expectedChar)
}

// performs a mutation
func mutate(char byte, operation Operation) byte {
	switch operation {
	case INCR:
		if char >= MAX_CHAR_CODE || char < MIN_CHAR_CODE {
			return MIN_CHAR_CODE
		}

		return char + 1
	case DECR:
		if char <= MIN_CHAR_CODE || char > MAX_CHAR_CODE {
			return MAX_CHAR_CODE
		}

		return char - 1
	}

	return char
}

// a memetic worker that mutates, evaluates and updates a candidate and returns the best mutation
func worker(candidate, expected []byte) <-chan WorkerResponse {
	response := make(chan WorkerResponse)

	go func() {
		defer close(response)

		cycles := 100
		totalDistance := 0

		pending := make([]int, 0, len(candidate))

		for i, digit := range candidate {
			d := distance(digit, expected[i])

			if d > 0 {
				pending = append(pending, i)
			}

			totalDistance += d
		}

		bestCandidate := slices.Clone(candidate)

		for cycle := 0; cycle < cycles && totalDistance != 0 && len(pending) > 0; cycle++ {
			pos := rand.IntN(len(pending))
			randomIdx := pending[pos]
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
					pending[pos] = pending[len(pending)-1]
					pending = pending[:len(pending)-1]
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

func uniformCrossover(fathers [][]byte) []byte {
	candidate := make([]byte, len(fathers[0]))

	for i := range len(candidate) {
		randomFatherIdx := rand.IntN(len(fathers))
		randomFather := fathers[randomFatherIdx]
		candidate[i] = randomFather[i]
	}

	return candidate
}

func crossover(results []WorkerResponse, combinationSize int) [][]byte {
	size := len(results)
	candidates := [][]byte{}

	elitism := int(0.05 * float64(size)) // 5% from elitsm
	random := int(0.05 * float64(size))  // 5% from random
	crossover := size - elitism - random

	for i := range elitism {
		candidates = append(candidates, results[i].Candidate)
	}

	fathersAmount := max(1, int(0.1*float64(size))) // top 10% are fathers
	fathers := [][]byte{}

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

func generateRandomCandidate(size int) []byte {
	candidate := make([]byte, size)

	for i := range size {
		candidate[i] = byte(MIN_CHAR_CODE + rand.IntN(MAX_CHAR_CODE-MIN_CHAR_CODE+1))
	}

	return candidate
}

func main() {
	const combinationSize = 300
	const populationSize = 50
	const iterations = 1000

	expected := generateRandomCandidate(combinationSize)
	candidates := make([][]byte, populationSize)

	for i := range populationSize {
		candidates[i] = generateRandomCandidate(combinationSize)
	}

	workers := make([]<-chan WorkerResponse, populationSize)
	results := make([]WorkerResponse, populationSize)

	start := time.Now()

	fmt.Printf("Searching for a perfect solution for the %d-character combination\n", combinationSize)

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
			fmt.Printf("Found a perfect solution for the %d-character combination with %d iterations that took %v\n", combinationSize, iteration+1, time.Since(start))
			return
		}

		candidates = crossover(results, combinationSize)
	}

	fmt.Println("The algorithm did not find a perfect solution.")
}
