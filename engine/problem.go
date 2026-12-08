package engine

type Problem[T any] interface {
	RandomCandidate() T
	Fitness(candidate T) int
	Mutate(candidate T) T
	Clone(candidate T) T
	Copy(dst, src T)
	Satisfy(result WorkerResponse[T]) bool
	SortCandidates(results []WorkerResponse[T])
	IsBetter(newScore, currentScore int) bool
	Print(bestResult WorkerResponse[T])
	Evolve(results []WorkerResponse[T]) []T
}
