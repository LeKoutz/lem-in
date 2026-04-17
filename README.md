# lem-in

An ant farm pathfinding solver using max-flow algorithm.

## Usage

```bash
go run . <filename>
```

## Algorithm

- Uses Edmonds-Karp (BFS-based max-flow) to find vertex-disjoint paths
- Splits each room into in/out nodes with capacity 1
- Iteratively finds augmenting paths, tracking the best solution
- Greedy ant distribution: assigns ants to paths with lowest score (path length + ants assigned)

## Run Examples

```bash
go run . examples/example00.txt
```