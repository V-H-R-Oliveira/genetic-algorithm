package utils

import (
	"math/rand/v2"
	"slices"
	"strconv"
)

// get a different index from i, i != j
func GetDifferentIndexFrom(i int, containerLength int) int {
	if containerLength > 1 {
		return (i + 1 + rand.IntN(containerLength-1)) % containerLength
	}

	return i
}

// shuffles a generic slice in place
func ShuffleSlice[T any](s []T) {
	rand.Shuffle(len(s), func(i, j int) {
		s[i], s[j] = s[j], s[i]
	})
}

// branchless abs integer operation
func AbsInt(num int) int {
	mask := num >> (strconv.IntSize - 1)
	return (num ^ mask) - mask
}

// get a random number between [minRange, maxRange]
func RandomNumber(minRange, maxRange int) int {
	return minRange + rand.IntN(maxRange-minRange+1)
}

/*
	Independent genes crossover helpers
*/

// generates a new candidate by picking a gene from a random parent
func UniformCrossover[T any](fathers [][]T) []T {
	candidate := make([]T, len(fathers[0]))

	for i := range len(candidate) {
		randomFatherIdx := rand.IntN(len(fathers))
		randomFather := fathers[randomFatherIdx]
		candidate[i] = randomFather[i]
	}

	return candidate
}

// generates a new candidate with content from both fathers segments
func KPointCrossover[T any](father, father2 []T, k int) []T {
	k = min(k, len(father)-1)

	if k <= 0 {
		return slices.Clone(father)
	}

	indexes := make([]int, len(father)-1)

	for i := range indexes {
		indexes[i] = i + 1
	}

	ShuffleSlice(indexes)

	kIndexes := indexes[:k]
	slices.Sort(kIndexes)
	kIndexes = append(kIndexes, len(father))

	candidate := make([]T, len(father))
	start := 0

	for i, kIdx := range kIndexes {
		if (i % 2) == 0 {
			copy(candidate[start:kIdx], father[start:kIdx])
		} else {
			copy(candidate[start:kIdx], father2[start:kIdx])
		}

		start = kIdx
	}

	return candidate
}

/*
	Dependent and unique genes crossover helpers
*/

// generates a new candidate with content from both fathers segments without duplication
func OrderCrossover[T comparable](father, father2 []T) []T {
	n := len(father)

	if n < 2 {
		return slices.Clone(father)
	}

	startCutIdx := rand.IntN(n - 1)
	endCutIdx := startCutIdx + 1 + rand.IntN(n-startCutIdx)

	candidate := make([]T, n)
	exists := make(map[T]bool, n)

	for i := startCutIdx; i < endCutIdx; i++ {
		exists[father[i]] = true
		candidate[i] = father[i]
	}

	readIdx := endCutIdx % n
	writeIdx := endCutIdx % n

	for remaining := n - (endCutIdx - startCutIdx); remaining > 0; {
		value := father2[readIdx]
		readIdx = (readIdx + 1) % n

		if _, ok := exists[value]; !ok {
			candidate[writeIdx] = value
			exists[value] = true
			writeIdx = (writeIdx + 1) % n
			remaining--
		}
	}

	return candidate
}
