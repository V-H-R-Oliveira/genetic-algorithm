package utils

import (
	"math/rand/v2"
	"slices"
	"strconv"
)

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

// get a random number between minRange and maxRange
func RandomNumber(minRange, maxRange int) int {
	return minRange + rand.IntN(maxRange-minRange+1)
}

/*
	Independent genes crossover helpers
*/

// creates a new candidate by picking a gene from a random parent
func UniformCrossover[T any](fathers [][]T) []T {
	candidate := make([]T, len(fathers[0]))

	for i := range len(candidate) {
		randomFatherIdx := rand.IntN(len(fathers))
		randomFather := fathers[randomFatherIdx]
		candidate[i] = randomFather[i]
	}

	return candidate
}

// creates a new candidate with content from both fathers segments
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
