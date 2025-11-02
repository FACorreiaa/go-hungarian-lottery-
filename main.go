// Software Engineering Test Solution in Go
// Author: Fernando Correia
// Date: October 28, 2025

// Overview:
// This program processes a file containing players' lottery picks (5 distinct numbers from 1-90 per line).
// After loading the data, it prints "READY" and waits for input from stdin, where each line represents a draw
// (5 distinct numbers). For each draw, it computes and prints the number of players with exactly 2, 3, 4, and 5 matches,
// separated by spaces.

package main

import (
	"bufio"
	"errors"
	"fmt"
	"math/bits"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
)

const numPlayers = 10_000_000 // Simulate 10 million players

// We use a [2]uint64 array as a bitset: numbers 1-64 in bitset[0] (bits 0-63),
// numbers 65-90 in bitset[1] (bits 0-25). This fits 90 bits into two 64-bit words,
// enabling fast bitwise intersection via AND and popcount for match counting.
// Validates: exactly 5 unique numbers in 1-90.
// parseLineToBitset converts a string of 5 numbers into a bitset.
func parseLineToBitset(line string) ([2]uint64, error) {
	var bitset [2]uint64
	nums := strings.Fields(line)
	if len(nums) != 5 {
		return bitset, errors.New("invalid line: must contain 5 numbers")
	}

	seen := make(map[int]bool, 5)
	for _, s := range nums {
		num, err := strconv.Atoi(s)
		if err != nil {
			return bitset, fmt.Errorf("invalid number: %s", s)
		}
		if num < 1 || num > 90 {
			return bitset, fmt.Errorf("number out of range (1-90): %d", num)
		}
		if seen[num] {
			return bitset, fmt.Errorf("duplicate number found: %d", num)
		}
		seen[num] = true

		if num <= 64 {
			bitset[0] |= 1 << (num - 1)
		} else {
			bitset[1] |= 1 << (num - 65)
		}
	}
	return bitset, nil
}

// Parallelizes across CPU cores: splits players into roughly equal chunks,
// spawns one goroutine per core to compute local match counts via bitwise AND and popcount (hardware-accelerated).
// Returns [6]int counts (index 0 unused; 1-5 for matches).
// countMatches processes a single draw against all player picks.
func countMatches(draw [2]uint64, players [][2]uint64) [6]int {
	numGoroutines := runtime.NumCPU()
	chunkSize := (len(players) + numGoroutines - 1) / numGoroutines
	var wg sync.WaitGroup
	countsChan := make(chan [6]int, numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		start := i * chunkSize
		end := start + chunkSize
		if end > len(players) {
			end = len(players)
		}
		if start >= end {
			continue
		}
		chunk := players[start:end]

		// Launch goroutine for chunk using WaitGroup.Go (Go 1.25+), which auto-manages Add(1)/Done().
		wg.Go(func() {
			var localCounts [6]int
			for _, pick := range chunk {
				// Bitwise AND finds common bits (intersections);
				// popcount sums set bits for match count.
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
		for j := range totalCounts {
			totalCounts[j] += local[j]
		}
	}
	return totalCounts
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "Usage: ./yourapp input.txt")
		os.Exit(1)
	}
	filePath := os.Args[1]

	file, err := os.Open(filePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening file: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	players := make([][2]uint64, 0, numPlayers)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		pick, err := parseLineToBitset(scanner.Text())
		if err != nil {
			// skip invalid lines
			continue
		}
		players = append(players, pick)
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Error reading file: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("READY")

	stdinScanner := bufio.NewScanner(os.Stdin)
	for stdinScanner.Scan() {
		draw, err := parseLineToBitset(stdinScanner.Text())
		if err != nil {
			// Skip invalid draws
			continue
		}

		totalCounts := countMatches(draw, players)

		fmt.Printf("%d %d %d %d\n", totalCounts[2], totalCounts[3], totalCounts[4], totalCounts[5])
	}
	if err := stdinScanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Error reading stdin: %v\n", err)
	}
}
