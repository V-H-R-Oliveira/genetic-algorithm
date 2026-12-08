package tasks

import (
	"cmp"
	"fmt"
	"math/rand/v2"
	"slices"

	"github.com/V-H-R-Oliveira/genetic-algorithm/engine"
	"github.com/V-H-R-Oliveira/genetic-algorithm/utils"
)

type Item struct {
	Weight int
	Price  int
}

type Knapsack struct {
	Items            []Item // initialized in the constructor, read only
	maxCapacity      int    // total weight in kg, read only
	largestItemPrice int    // read-only
}

func NewKnapsack(items, maxCapacity int) engine.Problem[[]uint8] {
	task := Knapsack{
		maxCapacity: maxCapacity,
	}

	initalItems := make([]Item, items)

	for i := range items {
		initalItems[i] = Item{
			Weight: max(1, rand.IntN(21)),  // between 1 and 20 kg
			Price:  max(1, rand.IntN(101)), // between 1$ and 100$
		}
	}

	task.Items = initalItems
	task.largestItemPrice = slices.MaxFunc(task.Items, func(a, b Item) int {
		return cmp.Compare(a.Price, b.Price)
	}).Price

	return task
}

// each position represents an item
func (k Knapsack) RandomCandidate() []uint8 {
	indices := make([]int, len(k.Items))

	for i := range indices {
		indices[i] = i
	}

	utils.ShuffleSlice(indices)
	candidate := make([]uint8, len(k.Items))
	totalWeight := 0

	for _, idx := range indices {
		if (totalWeight + k.Items[idx].Weight) <= k.maxCapacity {
			candidate[idx] = 1
			totalWeight += k.Items[idx].Weight
		}
	}

	return candidate
}

func (k Knapsack) Fitness(candidate []uint8) int {
	totalWeight := 0
	totalPrice := 0
	items := k.Items

	for i, isInside := range candidate {
		item := items[i]
		price := item.Price * int(isInside)
		totalWeight += item.Weight * int(isInside)
		totalPrice += price
	}

	if totalWeight <= k.maxCapacity {
		return totalPrice
	}

	overweight := totalWeight - k.maxCapacity
	return totalPrice - overweight*(k.largestItemPrice*10)
}

// just flip an item, if it is in the knapsack, remove it, otherwise insert it
func (k Knapsack) Mutate(candidate []uint8) []uint8 {
	randomIdx := rand.IntN(len(candidate))
	candidate[randomIdx] = 1 - candidate[randomIdx]
	return candidate
}

func (k Knapsack) Satisfy(result engine.WorkerResponse[[]uint8]) bool {
	return false
}

func (k Knapsack) Clone(candidate []uint8) []uint8 {
	return slices.Clone(candidate)
}

func (k Knapsack) Copy(dst, src []uint8) {
	copy(dst, src)
}

func (k Knapsack) SortCandidates(results []engine.WorkerResponse[[]uint8]) {
	slices.SortFunc(results, func(a, b engine.WorkerResponse[[]uint8]) int {
		return cmp.Compare(b.Distance, a.Distance)
	})
}

func (k Knapsack) IsBetter(newScore, currentScore int) bool {
	return newScore > currentScore
}

func (k Knapsack) Print(bestResult engine.WorkerResponse[[]uint8]) {
	totalWeight := 0

	for i, isIn := range bestResult.Candidate {
		if isIn == 1 {
			fmt.Printf("Item #%d: %d kg | %d $\n", i, k.Items[i].Weight, k.Items[i].Price)
			totalWeight += k.Items[i].Weight
		}
	}

	fmt.Println("Total Price ($):", bestResult.Distance)
	fmt.Println("Total Weight (kg):", totalWeight)
}

func (k Knapsack) Evolve(results []engine.WorkerResponse[[]uint8]) [][]uint8 {
	size := len(results)
	candidates := make([][]uint8, 0, size)

	elitism := int(0.05 * float64(size)) // 5% from elitsm
	random := int(0.05 * float64(size))  // 5% from random
	crossover := size - elitism - random

	for i := range elitism {
		candidates = append(candidates, k.Clone(results[i].Candidate))
	}

	fathersAmount := max(1, int(0.1*float64(size))) // top 10% are fathers
	fathers := make([][]uint8, 0, fathersAmount)

	for i := range fathersAmount {
		fathers = append(fathers, results[i].Candidate)
	}

	for range crossover {
		var candidate []uint8

		if len(fathers) <= 1 || rand.IntN(2) == 1 {
			candidate = utils.UniformCrossover(fathers)
		} else {
			idx1 := rand.IntN(len(fathers))
			idx2 := (idx1 + 1 + rand.IntN(len(fathers)-1)) % len(fathers)
			randomFather := fathers[idx1]
			randomFather2 := fathers[idx2]
			maxK := max(1, len(randomFather)/4)
			k := 1 + rand.IntN(maxK)
			candidate = utils.KPointCrossover(randomFather, randomFather2, k)
		}

		candidates = append(candidates, candidate)
	}

	for range random {
		candidate := k.RandomCandidate()
		candidates = append(candidates, candidate)
	}

	utils.ShuffleSlice(candidates)
	return candidates
}
