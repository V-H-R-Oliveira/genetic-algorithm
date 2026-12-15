# Genetic Algorithm Engine

## Tasks
- Find an exact solution (where distance equals 0) for an N-character combination.
- Find the best combination of items that fits in the knapsack and maximizes the total value.
- Find the shortest path in a complete graph, in which all nodes are visited exactly once.
- Find a solution for the game Mastermind with a code of length N, using 6 possible colors.

## Architecture
- A mutation function that randomly changes a value of the candidate.
- A fitness function that calculates a score for the candidate.
- A worker that executes an evolution cycle of random mutation, evaluation and updates.
- A crossover function that combines evolutions using elitism, random candidates and custom crossover.

## Parameters
- Each worker runs a maximum of 100 evolution cycles.
- The population maintains a constant size of 50 candidates.
- The experiment runs for a maximum of 1,000 iterations.

## Results
Based on 5 test runs:

**For a 100-character combination:**
- Between 56 and 67 iterations
- Between 18.77 ms and 23.19 ms

**For a 200-character combination:**
- Between 117 and 143 iterations
- Between 58.48 ms and 61.34 ms

**For a 300-character combination:**
- Between 180 and 206 iterations
- Between 110.18 ms and 128.19 ms
