package utils

import "math/rand/v2"

// shuffles a generic slice in place
func ShuffleSlice[T any](s []T) {
	rand.Shuffle(len(s), func(i, j int) {
		s[i], s[j] = s[j], s[i]
	})
}

func UniformCrossover[T any](fathers [][]T) []T {
	candidate := make([]T, len(fathers[0]))

	for i := range len(candidate) {
		randomFatherIdx := rand.IntN(len(fathers))
		randomFather := fathers[randomFatherIdx]
		candidate[i] = randomFather[i]
	}

	return candidate
}
