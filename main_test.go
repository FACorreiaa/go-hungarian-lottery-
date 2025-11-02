package main

import (
	"bufio"
	"math/bits"
	"math/rand"
	"os"
	"runtime"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

// --- Test Data Setup ---

// Global variables to hold our test data.
// We generate this data only ONCE to avoid slowing down the benchmarks.
var (
	playersInts    [][5]int
	playersBitsets [][2]uint64
	setupOnce      sync.Once
)

// generateRandomPick creates a single, valid lottery pick with 5 distinct numbers.
func generateRandomPick() [5]int {
	var pick [5]int
	seen := make(map[int]bool)
	for i := 0; i < 5; {
		num := rand.Intn(90) + 1
		if !seen[num] {
			seen[num] = true
			pick[i] = num
			i++
		}
	}
	return pick
}

// setup generates the test data for all benchmarks.
// sync.Once ensures this expensive operation runs only a single time.
func setup() {
	// Pre-allocate slices for performance
	playersInts = make([][5]int, numPlayers)
	playersBitsets = make([][2]uint64, numPlayers)

	for i := 0; i < numPlayers; i++ {
		pickInts := generateRandomPick()
		playersInts[i] = pickInts

		// Convert the int array to its bitset representation
		var pickBitset [2]uint64
		for _, num := range pickInts {
			if num <= 64 {
				pickBitset[0] |= 1 << (num - 1)
			} else {
				pickBitset[1] |= 1 << (num - 65)
			}
		}
		playersBitsets[i] = pickBitset
	}
}

// --- Benchmark Functions ---

// BenchmarkUnoptimised tests the version using [5]int slices and a boolean array lookup.
func BenchmarkUnoptimised(b *testing.B) {
	setupOnce.Do(setup) // Ensure test data is generated
	draw := [5]int{10, 20, 30, 40, 50}

	b.ReportAllocs()
	b.ResetTimer() // Start the timer after setup

	// The benchmark runs this loop b.N times and measures the duration.
	for i := 0; i < b.N; i++ {
		// Create a set for draw numbers for each iteration
		var drawSet [91]bool
		for _, num := range draw {
			drawSet[num] = true
		}

		var counts [6]int
		for _, pick := range playersInts {
			match := 0
			for _, num := range pick {
				if drawSet[num] {
					match++
				}
			}
			counts[match]++
		}
	}
}

// BenchmarkOptimised_Sequential tests the bitset version running on a single core.
func BenchmarkOptimised_Sequential(b *testing.B) {
	setupOnce.Do(setup)
	var draw [2]uint64
	for _, num := range []int{10, 20, 30, 40, 50} {
		if num <= 64 {
			draw[0] |= 1 << (num - 1)
		} else {
			draw[1] |= 1 << (num - 65)
		}
	}

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		var counts [6]int
		for _, pick := range playersBitsets {
			match := bits.OnesCount64(draw[0]&pick[0]) + bits.OnesCount64(draw[1]&pick[1])
			counts[match]++
		}
	}
}

// BenchmarkOptimised_Parallel tests the bitset version using multiple goroutines.
func BenchmarkOptimised_Parallel(b *testing.B) {
	setupOnce.Do(setup)
	var draw [2]uint64
	for _, num := range []int{10, 20, 30, 40, 50} {
		if num <= 64 {
			draw[0] |= 1 << (num - 1)
		} else {
			draw[1] |= 1 << (num - 65)
		}
	}

	numGoroutines := runtime.NumCPU()

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		var wg sync.WaitGroup
		countsChan := make(chan [6]int, numGoroutines)
		chunkSize := (len(playersBitsets) + numGoroutines - 1) / numGoroutines

		for j := 0; j < numGoroutines; j++ {
			start := j * chunkSize
			end := start + chunkSize
			if end > len(playersBitsets) {
				end = len(playersBitsets)
			}
			if start >= end {
				continue
			}
			chunk := playersBitsets[start:end]
			wg.Go(func() {
				var localCounts [6]int
				for _, pick := range chunk {
					match := bits.OnesCount64(draw[0]&pick[0]) + bits.OnesCount64(draw[1]&pick[1])
					localCounts[match]++
				}
				countsChan <- localCounts
			})
		}

		wg.Wait()
		close(countsChan)

		var totalCounts [6]int
		for local := range countsChan {
			for k := range totalCounts {
				totalCounts[k] += local[k]
			}
		}
	}
}

// Integration Benchmark Tests for the full pipeline would go here
func BenchmarkFullFlow_FromFile(b *testing.B) {
	filePath := "10m-v2 (1).txt"
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		b.Skipf("Skipping benchmark: data file not found at %s", filePath)
	}

	// This setup runs ONCE for the entire benchmark.
	file, err := os.Open(filePath)
	if err != nil {
		b.Fatalf("Error opening file: %v", err)
	}
	defer file.Close()

	players := make([][2]uint64, 0, 10000000)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		pick, err := parseLineToBitset(scanner.Text())
		if err != nil {
			continue
		}
		players = append(players, pick)
	}
	if err := scanner.Err(); err != nil {
		b.Fatalf("Error reading file: %v", err)
	}

	// Prepare the draw for the benchmark loop
	draw, _ := parseLineToBitset("10 20 30 40 50")

	b.ReportAllocs()
	b.ResetTimer()

	// The actual benchmark loop
	for i := 0; i < b.N; i++ {
		_ = countMatches(draw, players)
	}
}

// # Tests for helper functions

func TestParseLineToBitset(t *testing.T) {
	// Use an assertion object for cleaner test syntax
	assert := assert.New(t)

	t.Run("Valid line", func(t *testing.T) {
		line := "1 2 65 89 90"
		bitset, err := parseLineToBitset(line)

		assert.NoError(err, "Should not return an error for a valid line")

		// Manually calculate the expected bitset
		var expected [2]uint64
		expected[0] |= 1 << (1 - 1)   // for 1
		expected[0] |= 1 << (2 - 1)   // for 2
		expected[1] |= 1 << (65 - 65) // for 65
		expected[1] |= 1 << (89 - 65) // for 89
		expected[1] |= 1 << (90 - 65) // for 90

		assert.Equal(expected, bitset, "Bitset should be correctly calculated")
	})

	t.Run("Invalid line - not enough numbers", func(t *testing.T) {
		_, err := parseLineToBitset("1 2 3 4")
		assert.Error(err, "Should return an error for less than 5 numbers")
	})

	t.Run("Invalid line - number out of range", func(t *testing.T) {
		_, err := parseLineToBitset("1 2 3 4 91")
		assert.Error(err, "Should return an error for numbers > 90")
	})

	t.Run("Invalid line - duplicate numbers", func(t *testing.T) {
		_, err := parseLineToBitset("1 2 3 4 4")
		assert.Error(err, "Should return an error for duplicate numbers")
	})

	t.Run("Invalid line - non-numeric input", func(t *testing.T) {
		_, err := parseLineToBitset("1 2 3 4 five")
		assert.Error(err, "Should return an error for non-numeric input")
	})
}

func TestCountMatches(t *testing.T) {
	assert := assert.New(t)

	// Helper function to create bitsets directly from int slices for this test
	createTestBitset := func(nums []int) [2]uint64 {
		var bs [2]uint64
		for _, num := range nums {
			if num <= 64 {
				bs[0] |= 1 << (num - 1)
			} else {
				bs[1] |= 1 << (num - 65)
			}
		}
		return bs
	}

	players := [][2]uint64{
		createTestBitset([]int{1, 2, 3, 4, 5}),      // 5 matches
		createTestBitset([]int{1, 2, 3, 4, 6}),      // 4 matches
		createTestBitset([]int{1, 2, 3, 7, 8}),      // 3 matches
		createTestBitset([]int{1, 2, 9, 10, 11}),    // 2 matches
		createTestBitset([]int{1, 12, 13, 14, 15}),  // 1 match
		createTestBitset([]int{16, 17, 18, 19, 20}), // 0 matches
		createTestBitset([]int{1, 2, 3, 21, 22}),    // another 3 matches
	}

	draw := createTestBitset([]int{1, 2, 3, 4, 5})
	counts := countMatches(draw, players)

	expected := [6]int{1, 1, 1, 2, 1, 1}

	assert.Equal(expected, counts, "The match counts should be calculated correctly")
}
