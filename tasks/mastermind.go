package tasks

import (
	"bytes"
	"cmp"
	"fmt"
	"math/rand/v2"
	"slices"

	"github.com/V-H-R-Oliveira/genetic-algorithm/engine"
	"github.com/V-H-R-Oliveira/genetic-algorithm/utils"
)

type Mastermind struct {
	colors   [6]byte
	expected []byte
	size     int
}

func NewMastermind(keySize int) engine.Problem[[]byte] {
	colors := [6]byte{'r', 'g', 'b', 'y', 'o', 'w'}

	task := Mastermind{
		colors: colors,
		size:   keySize,
	}

	task.expected = task.RandomCandidate()
	return task
}

func (m Mastermind) RandomCandidate() []byte {
	candidate := make([]byte, m.size)

	for i := range m.size {
		color := m.colors[rand.IntN(len(m.colors))]
		candidate[i] = byte(color)
	}

	return candidate
}

func (m Mastermind) Fitness(candidate []byte) int {
	exact := 0
	partial := 0
	var unmatched [256]int

	for i, color := range candidate {
		if color == m.expected[i] {
			exact++
		} else {
			unmatched[m.expected[i]]++
		}
	}

	if exact == len(m.expected) {
		return 0
	}

	for i, color := range candidate {
		if color != m.expected[i] && unmatched[color] > 0 {
			partial++
			unmatched[color]--
		}
	}

	return len(m.expected)*3 - (exact*3 + partial)
}

func (m Mastermind) Mutate(candidate []byte) []byte {
	if rand.Float32() < 0.75 {
		idx := rand.IntN(len(candidate))
		candidate[idx] = m.colors[rand.IntN(len(m.colors))]
	} else {
		i := rand.IntN(len(candidate))
		j := utils.GetDifferentIndexFrom(i, len(candidate))
		candidate[i], candidate[j] = candidate[j], candidate[i]
	}

	return candidate
}

func (m Mastermind) Satisfy(result engine.WorkerResponse[[]byte]) bool {
	return result.Distance == 0
}

func (m Mastermind) Clone(candidate []byte) []byte {
	return slices.Clone(candidate)
}

func (m Mastermind) Copy(dst, src []byte) {
	copy(dst, src)
}

func (m Mastermind) SortCandidates(results []engine.WorkerResponse[[]byte]) {
	slices.SortFunc(results, func(a, b engine.WorkerResponse[[]byte]) int {
		return cmp.Compare(a.Distance, b.Distance)
	})
}

func (m Mastermind) IsBetter(newScore, currentScore int) bool {
	return newScore < currentScore
}

func (m Mastermind) Print(bestResult engine.WorkerResponse[[]byte]) {
	fmt.Println("Expect:", string(m.expected), "got:", string(bestResult.Candidate))
	fmt.Println("Is correct:", bytes.Equal(m.expected, bestResult.Candidate))
	fmt.Println("Distance:", bestResult.Distance)
}

func (m Mastermind) Evolve(results []engine.WorkerResponse[[]byte]) [][]byte {
	size := len(results)
	candidates := make([][]byte, 0, size)

	elitism := int(0.05 * float64(size)) // 5% from elitsm
	random := int(0.05 * float64(size))  // 5% from random
	crossover := size - elitism - random

	for i := range elitism {
		candidates = append(candidates, m.Clone(results[i].Candidate))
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
		candidate := m.RandomCandidate()
		candidates = append(candidates, candidate)
	}

	utils.ShuffleSlice(candidates)
	return candidates
}
