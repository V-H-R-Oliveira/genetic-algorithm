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
	Items       []Item // initialized in the constructor, read only
	maxCapacity int    // total weight in kg, read only
}

func NewKnapsack(items, maxCapacity int) engine.Problem[[]bool] {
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

	return task
}

// each position represents an item
func (k Knapsack) RandomCandidate() []bool {
	candidate := make([]bool, len(k.Items))
	indices := make([]int, len(k.Items))

	for i := range indices {
		indices[i] = i
	}

	utils.ShuffleSlice(indices)
	totalWeight := 0

	for _, idx := range indices {
		if (totalWeight + k.Items[idx].Weight) <= k.maxCapacity {
			candidate[idx] = true
			totalWeight += k.Items[idx].Weight
		}
	}

	return candidate
}

func (k Knapsack) Fitness(candidate []bool) int {
	totalWeight := 0
	totalPrice := 0
	largestItemPrice := 0
	items := k.Items

	for i, isInside := range candidate {
		include := 0

		if isInside {
			include = 1
		}

		item := items[i]
		price := item.Price * include

		totalWeight += item.Weight * include
		totalPrice += price

		if price > largestItemPrice {
			largestItemPrice = price
		}
	}

	if totalWeight <= k.maxCapacity {
		return totalPrice
	}

	overweight := totalWeight - k.maxCapacity
	return totalPrice - overweight*(largestItemPrice*10)
}

// just flip an item, if it is in the knapsack, remove it, otherwise insert it
func (k Knapsack) Mutate(candidate []bool) []bool {
	randomIdx := rand.IntN(len(candidate))
	candidate[randomIdx] = !candidate[randomIdx]
	return candidate
}

func (k Knapsack) Satisfy(result engine.WorkerResponse[[]bool]) bool {
	return false
}

func (k Knapsack) Clone(candidate []bool) []bool {
	return slices.Clone(candidate)
}

func (k Knapsack) Copy(dst, src []bool) {
	copy(dst, src)
}

func (k Knapsack) SortCandidates(results []engine.WorkerResponse[[]bool]) {
	slices.SortFunc(results, func(a, b engine.WorkerResponse[[]bool]) int {
		return cmp.Compare(b.Distance, a.Distance)
	})
}

func (k Knapsack) IsBetter(newScore, currentScore int) bool {
	return newScore > currentScore
}

func (k Knapsack) Print(bestResult engine.WorkerResponse[[]bool]) {
	totalWeight := 0

	for i, isIn := range bestResult.Candidate {
		if isIn {
			fmt.Printf("Item #%d: %d kg | %d $\n", i, k.Items[i].Weight, k.Items[i].Price)
			totalWeight += k.Items[i].Weight
		}
	}

	fmt.Println("Total Price ($):", bestResult.Distance)
	fmt.Println("Total Weight (kg):", totalWeight)
}

func (k Knapsack) Evolve(results []engine.WorkerResponse[[]bool]) [][]bool {
	size := len(results)
	candidates := make([][]bool, 0, size)

	elitism := int(0.05 * float64(size)) // 5% from elitsm
	random := int(0.05 * float64(size))  // 5% from random
	crossover := size - elitism - random

	for i := range elitism {
		candidates = append(candidates, results[i].Candidate)
	}

	fathersAmount := max(1, int(0.1*float64(size))) // top 10% are fathers
	fathers := make([][]bool, 0, fathersAmount)

	for i := range fathersAmount {
		fathers = append(fathers, results[i].Candidate)
	}

	for range crossover {
		var candidate []bool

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
