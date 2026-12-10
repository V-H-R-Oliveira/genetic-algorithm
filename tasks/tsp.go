package tasks

import (
	"cmp"
	"fmt"
	"math/rand/v2"
	"slices"

	"github.com/V-H-R-Oliveira/genetic-algorithm/engine"
	"github.com/V-H-R-Oliveira/genetic-algorithm/utils"
)

type Tsp struct {
	neighborhood [][]int
}

type point struct {
	x int
	y int
}

func generateNeighborhood(cities int) [][]int {
	neighborhood := make([][]int, cities)

	for i := range neighborhood {
		neighborhood[i] = make([]int, cities)
	}

	points := make([]point, cities)

	for i := range points {
		points[i] = point{
			x: rand.IntN(1001),
			y: rand.IntN(1001),
		}
	}

	for i := range cities {
		for j := i + 1; j < cities; j++ {
			manhattanDistance := utils.AbsInt(points[i].x-points[j].x) + utils.AbsInt(points[i].y-points[j].y)
			neighborhood[i][j] = manhattanDistance
			neighborhood[j][i] = manhattanDistance
		}
	}

	return neighborhood
}

func NewTsp(cities int) engine.Problem[[]int] {
	return Tsp{
		neighborhood: generateNeighborhood(cities),
	}
}

func (t Tsp) RandomCandidate() []int {
	candidate := make([]int, len(t.neighborhood))

	for i := range candidate {
		candidate[i] = i
	}

	utils.ShuffleSlice(candidate)
	return candidate
}

func (t Tsp) Fitness(candidate []int) int {
	if len(candidate) <= 1 {
		return 0
	}

	totalDistance := 0

	for i := 1; i < len(candidate); i++ {
		totalDistance += t.neighborhood[candidate[i-1]][candidate[i]]
	}

	totalDistance += t.neighborhood[candidate[len(candidate)-1]][candidate[0]]
	return totalDistance
}

// func (t Tsp) Mutate(candidate []int) []int {
// 	n := len(candidate)

// 	if n <= 1 {
// 		return candidate
// 	}

// 	randomIdx := rand.IntN(n)
// 	randomIdx2 := (randomIdx + 1 + rand.IntN(n-1)) % n
// 	candidate[randomIdx], candidate[randomIdx2] = candidate[randomIdx2], candidate[randomIdx]
// 	return candidate
// }

func (t Tsp) Mutate(candidate []int) []int {
	n := len(candidate)

	if n <= 1 {
		return candidate
	}

	randomIdx := rand.IntN(n)
	randomIdx2 := (randomIdx + 1 + rand.IntN(n-1)) % n

	if randomIdx > randomIdx2 {
		randomIdx, randomIdx2 = randomIdx2, randomIdx
	}

	slices.Reverse(candidate[randomIdx : randomIdx2+1])
	return candidate
}

func (t Tsp) Satisfy(result engine.WorkerResponse[[]int]) bool {
	return false
}

func (t Tsp) Clone(candidate []int) []int {
	return slices.Clone(candidate)
}

func (t Tsp) Copy(dst, src []int) {
	copy(dst, src)
}

func (t Tsp) SortCandidates(results []engine.WorkerResponse[[]int]) {
	slices.SortFunc(results, func(a, b engine.WorkerResponse[[]int]) int {
		return cmp.Compare(a.Distance, b.Distance)
	})
}

func (t Tsp) IsBetter(newScore, currentScore int) bool {
	return newScore < currentScore
}

func (t Tsp) Print(bestResult engine.WorkerResponse[[]int]) {
	fmt.Println("Shortest path", bestResult.Candidate)
	fmt.Println("Total distance (km)", bestResult.Distance)
	total := 0

	for i := 1; i < len(bestResult.Candidate); i++ {
		previous := bestResult.Candidate[i-1]
		current := bestResult.Candidate[i]
		pathDistance := t.neighborhood[previous][current]
		fmt.Printf("%d -> %d (%d)\n", previous, current, pathDistance)
		total += pathDistance
	}

	initial := bestResult.Candidate[0]
	last := bestResult.Candidate[len(bestResult.Candidate)-1]
	fmt.Printf("%d -> %d (%d)\n", last, initial, t.neighborhood[initial][last])

	total += t.neighborhood[initial][last]

	if total != bestResult.Distance {
		fmt.Println("Something went wrong")
	}
}

func (t Tsp) Evolve(results []engine.WorkerResponse[[]int]) [][]int {
	size := len(results)
	candidates := make([][]int, 0, size)

	elitism := int(0.05 * float64(size))
	random := int(0.05 * float64(size))

	for i := range elitism {
		candidates = append(candidates, t.Clone(results[i].Candidate))
	}

	fathersAmount := min(size, max(2, int(0.1*float64(size))))
	fathers := make([][]int, 0, fathersAmount)

	for i := range fathersAmount {
		fathers = append(fathers, results[i].Candidate)
	}

	crossover := size - elitism - random

	for range crossover {
		idx1 := rand.IntN(len(fathers))
		idx2 := (idx1 + 1 + rand.IntN(len(fathers)-1)) % len(fathers)
		randomFather := fathers[idx1]
		randomFather2 := fathers[idx2]
		candidate := utils.OrderCrossover(randomFather, randomFather2)
		candidates = append(candidates, candidate)
	}

	for range random {
		candidate := t.RandomCandidate()
		candidates = append(candidates, candidate)
	}

	utils.ShuffleSlice(candidates)
	return candidates
}
