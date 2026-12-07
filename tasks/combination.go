package tasks

import (
	"cmp"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"

	"github.com/V-H-R-Oliveira/genetic-algorithm/engine"
)

const minCharCode = 33
const maxCharCode = 126

type operation int

const (
	incr operation = iota
	decr
	totalOps // acts like a counter
)

type Combination struct {
	expected []byte
	size     int
}

func NewCombination(size int) engine.Problem[[]byte] {
	task := Combination{
		size: size,
	}
	task.expected = task.RandomCandidate()
	return task
}

func (c Combination) RandomCandidate() []byte {
	candidate := make([]byte, c.size)

	for i := range c.size {
		candidate[i] = byte(minCharCode + rand.IntN(maxCharCode-minCharCode+1))
	}

	return candidate
}

// fitness function that returns the distance between the mutated digit and the expected digit
func (c Combination) Fitness(candidate []byte) int {
	totalDistance := 0

	for i, char := range candidate {
		expectedChar := c.expected[i]
		totalDistance += int(math.Abs(float64(int(char) - int(expectedChar))))
	}

	return totalDistance
}

func (c Combination) Mutate(candidate []byte) []byte {
	operation := operation(rand.IntN(int(totalOps)))

	randomIdx := rand.IntN(len(candidate))
	randomCharacter := candidate[randomIdx]

	switch operation {
	case incr:
		if randomCharacter >= maxCharCode || randomCharacter < minCharCode {
			candidate[randomIdx] = minCharCode
		} else {
			candidate[randomIdx] = randomCharacter + 1
		}
	case decr:
		if randomCharacter <= minCharCode || randomCharacter > maxCharCode {
			candidate[randomIdx] = maxCharCode
		} else {
			candidate[randomIdx] = randomCharacter - 1
		}
	}

	return candidate
}

// Uniform crossover
func (c Combination) Crossover(fathers [][]byte) []byte {
	candidate := make([]byte, len(fathers[0]))

	for i := range len(candidate) {
		randomFatherIdx := rand.IntN(len(fathers))
		randomFather := fathers[randomFatherIdx]
		candidate[i] = randomFather[i]
	}

	return candidate
}

func (c Combination) Satisfy(result engine.WorkerResponse[[]byte]) bool {
	return result.Distance == 0
}

func (c Combination) Clone(candidate []byte) []byte {
	return slices.Clone(candidate)
}

func (c Combination) Copy(dst, src []byte) {
	copy(dst, src)
}

func (c Combination) SortCandidates(results []engine.WorkerResponse[[]byte]) {
	slices.SortFunc(results, func(a, b engine.WorkerResponse[[]byte]) int {
		return cmp.Compare(a.Distance, b.Distance)
	})
}

func (c Combination) IsBetter(newScore, currentScore int) bool {
	return newScore < currentScore
}

func (c Combination) Print(bestResult engine.WorkerResponse[[]byte]) {
	fmt.Println("Expected:", string(c.expected))
	fmt.Println("Got", string(bestResult.Candidate))
	fmt.Println("Distance:", bestResult.Distance)
}
