# Alpaca's Software Engineering Test

## Hungarian Lottery

The primary goal for the query phase of this program was to ensure that for a dataset of 10 million player picks, the results for any given draw could be reported in 100ms or less.
To achieve and validate this, an iterative approach to optimization was taken, with performance measured at each stage using Go's built-in benchmarking tools. The final parallelized solution processes a query in approximately 2.5 milliseconds, vastly exceeding the performance target.

### Optimised Solution

1. Step 1. I started with a simple baseline solution doing single thread and a fixed size array [][5]int. 
The program iterated through all 10 million players. For each player, it iterated through their 5 numbers and checked for their presence in the boolean array [91]bool to serve as a fast lookup set. The bench was around 55ms on my machine as seen below.

2. Step 2. The first optimisation I did was to change the core data structure to minimize computation during a query.
Each player's pick was converted into a [2]uint64 bitset. This compact representation uses only 16 bytes (vs. 40 bytes for [5]int) and, more importantly, allows for extremely fast matching. 
The process of counting matches between a draw and a pick is reduced to a few highly efficient CPU instructions: two bitwise AND operations and two bits.OnesCount64 calls. This operation is faster than an interative lookup.
This reduced the baseline solution from 55ms to 17ms.

3. Step 3. The last optimisation made leverages modern multi-core processors to parallelize the computation.
The bitset algorithm from Step 2 was parallelized using a "scatter-gather" pattern. The 10 million player dataset is divided into chunks, one for each available CPU core (runtime.NumCPU()). A goroutine is launched to process each chunk concurrently. The results are then aggregated from all goroutines to produce the final counts.
This brought the solution from 17ms to 2.7ms.

### Technical Analysis

- Players' picks are stored as a slice of [2]uint64 bitsets (bits 1-90 set for numbers; ~3.125B possible, but only 90 bits needed). This is compact (~16 bytes per pick vs. 40 for [5]int) and allows fast match counting via bitwise AND and popcount.
- For each draw, a similar [2]uint64 bitset is created.

Bitsets reduce match counting to constant time per player (bitwise AND + two counts), and parallelization leverages multi-core for linear speedup.

- Bitsets for compact storage and O(1) match counting per player (bitwise ops).
- Parallelization: Divide players into chunks (e.g., runtime.NumCPU()), use goroutines for counting.
- Bufio for efficient I/O; duplicate validation during parsing.

Benchmark results:
```bash
❯ make bench
go test -bench=. -benchmem
goos: darwin
goarch: arm64
pkg: hungarian_lottery
cpu: Apple M3 Pro
BenchmarkUnoptimised-11                       21          55834431 ns/op               0 B/op          0 allocs/op
BenchmarkOptimised_Sequential-11              73          17000155 ns/op               0 B/op          0 allocs/op
BenchmarkOptimised_Parallel-11               424           2777935 ns/op            1723 B/op         24 allocs/op
BenchmarkFullFlow_FromFile-11                434           2762700 ns/op            1624 B/op         24 allocs/op
PASS
ok      hungarian_lottery       12.362s
```
### Run time

- Preprocessing the input file is O(N) time and space (where N is the number of players, up to 10M). 
- Each query (draw) is O(N) time in total across all goroutines, or O(N/P) wall time with P processors, assuming perfect parallelism.

### Improve calculation speed
- Advanced Bit Operations/SIMD using the cpu package or ```github.com/templexxx/reedsolomon``` for SIMD utils. 
- Precomputations could be done in countMatches function but with the current Benchmark results, I decided to have it simple.
- Mmap the input file for faster loading of huge datasets.

### Handle more players

- Duplicate pre grouping: Since picks are from C(90,5) ≈43.95M unique combos, group identical bitsets during preprocessing (map[ [2]uint64 ] int for count per unique pick). 
- Distributed Sharding: Split players across nodes (for example, Kubernetes pods with shared Redis for aggregation) where each node computes partial counts
- Kafka: A distributed event store like Kafka could be used if input streaming file is
superior than 1TB.
- Database Integration: For massive scale could store in ClickHouse/PostgreSQL with columnar storage/bitset extensions and query wuth SQL vector ops.
- Cloud Scaling: Deploy as serverless (AWS Lamba). 

### Dependencies
- Requires Go 1.25 (wg.Go)
- Testify for tests

### Build and test on Linux
```make build-linux```

and run in with your data file:
```./hungarian_lottery_linux path/to/your/input.txt```
# go-hungarian-lottery-
