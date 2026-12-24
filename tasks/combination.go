package tasks

import (
	"bytes"
	"cmp"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"

	"github.com/V-H-R-Oliveira/genetic-algorithm/engine"
	"github.com/V-H-R-Oliveira/genetic-algorithm/utils"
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
		candidate[i] = byte(utils.RandomNumber(minCharCode, maxCharCode))
	}

	return candidate
}

// fitness function that returns the distance between the mutated digit and the expected digit
func (c Combination) Fitness(candidate []byte) int {
	expected := c.expected

	if len(expected) != len(candidate) {
		return math.MaxInt
	}

	totalDistance := 0

	for i, char := range candidate {
		totalDistance += utils.AbsInt(int(char) - int(expected[i]))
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
	fmt.Println("Is correct:", bytes.Equal(c.expected, bestResult.Candidate))
	fmt.Println("Distance:", bestResult.Distance)
}

func (c Combination) Evolve(results []engine.WorkerResponse[[]byte]) [][]byte {
	size := len(results)
	candidates := make([][]byte, 0, size)

	elitism := int(0.05 * float64(size)) // 5% from elitsm
	random := int(0.05 * float64(size))  // 5% from random
	crossover := size - elitism - random

	for i := range elitism {
		candidates = append(candidates, c.Clone(results[i].Candidate))
	}

	fathersAmount := max(1, int(0.1*float64(size))) // top 10% are fathers
	fathers := make([][]byte, 0, fathersAmount)

	for i := range fathersAmount {
		fathers = append(fathers, results[i].Candidate)
	}

	for range crossover {
		var candidate []byte

		if len(fathers) <= 1 || rand.IntN(2) == 1 {
			candidate = utils.UniformCrossover(fathers)
		} else {
			idx1 := rand.IntN(len(fathers))
			idx2 := utils.GetDifferentIndexFrom(idx1, len(fathers))
			randomFather := fathers[idx1]
			randomFather2 := fathers[idx2]
			maxK := max(1, len(randomFather)/4)
			k := 1 + rand.IntN(maxK)
			candidate = utils.KPointCrossover(randomFather, randomFather2, k)
		}

		candidates = append(candidates, candidate)
	}

	for range random {
		candidate := c.RandomCandidate()
		candidates = append(candidates, candidate)
	}

	utils.ShuffleSlice(candidates)
	return candidates
}
