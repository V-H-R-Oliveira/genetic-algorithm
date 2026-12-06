# Genetic Algorithm

## Objective

Find an exact solution (where distance equals 0) for an N-character combination.

## Architecture

- Character Set: Includes all printable ASCII characters, excluding whitespace.
- Mutation: A simple function that randomly increments or decrements a single character.
- Fitness: A simple function that measures the distance between the mutated character and the target character.
- Evolution Cycle: A function that performs N cycles of random mutation, evaluation and updates.
- Crossover: A function that combines results using elitism, random candidates and uniform crossover.

## Parameters

- The default combination size is 300 characters.
- Each worker runs a maximum of 100 cycles of random mutation, evaluation and updates.
- The population maintains a constant size of 50 candidates.
- The experiment runs for a maximum of 1,000 iterations.

## Results (V0 with heuristic)

Running 5 times:

For a 100-character combination:

- Between 23 and 26 iterations
- Between 5.56 ms and 12.72 ms

For a 200-character combination:

- Between 50 and 53 iterations
- Between 16.44 ms and 20.86 ms

For a 300-character combination:

- Between 72 and 87 iterations
- Between 30.60 ms and 36.13 ms

## Results (v1 with generic black box test)

Running 5 times:

For a 100-character combination:

- Between 56 and 67 iterations
- Between 18.77 ms and 23.19 ms

For a 200-character combination:

- Between 117 and 143 iterations
- Between 58.48 ms and 61.34 ms

For a 300-character combination:

- Between 180 and 206 iterations
- Between 110.18 ms and 128.19 ms