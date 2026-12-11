// Daiguin Millogo 260ADB180s
// Resources used: Tour of Go (go.dev/tour); AI (Claude, claude.ai) for help with all functions, link: <paste your chat link here>

package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "Daiguin"
	StudentSurname = "Millogo"
	StudentID      = "260ADB180"
)

// AI (Claude): prompt "help me write the functions for the gosort lab, keep the code simple".
//   I used the code from the AI and checked that I understand every line.

// ChunkCount returns ceil(sqrt(n)), but never fewer than 4. (grade 4)
func ChunkCount(n int) int {
	k := int(math.Ceil(math.Sqrt(float64(n))))
	if k < 4 {
		k = 4
	}
	return k
}

// SplitChunks splits nums into k chunks, larger chunks first. (grade 5)
func SplitChunks(nums []int, k int) [][]int {
	size := len(nums) / k  // normal size of a chunk
	extra := len(nums) % k // the first "extra" chunks get one more number

	chunks := make([][]int, k)
	start := 0
	for i := 0; i < k; i++ {
		end := start + size
		if i < extra {
			end++
		}
		chunks[i] = nums[start:end]
		start = end
	}
	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice. (grade 6)
func MergeTwo(a, b []int) []int {
	result := []int{}
	i := 0
	j := 0
	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}
	// add what is left in a or in b
	for i < len(a) {
		result = append(result, a[i])
		i++
	}
	for j < len(b) {
		result = append(result, b[j])
		j++
	}
	return result
}

// MergeAll merges all sorted chunks into one sorted slice. (grade 7)
// The chunks are merged two by two (1+2, 3+4, ...) until only one is left.
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return nil
	}
	for len(chunks) > 1 {
		var next [][]int
		for i := 0; i < len(chunks); i += 2 {
			if i+1 < len(chunks) {
				next = append(next, MergeTwo(chunks[i], chunks[i+1]))
			} else {
				next = append(next, chunks[i]) // last chunk has no partner
			}
		}
		chunks = next
	}
	return MergeTwo(chunks[0], nil) // returns a new slice
}

// SortChunks sorts every chunk in its own goroutine and waits for all. (grade 8)
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup
	for _, chunk := range chunks {
		wg.Add(1)
		go func(c []int) {
			defer wg.Done()
			sortFn(c)
		}(chunk)
	}
	wg.Wait()
}

// ConcurrentSort sorts a copy of nums using the functions above. (grade 9)
func ConcurrentSort(nums []int) []int {
	// copy nums first, so that sorting the chunks does not change nums
	numsCopy := make([]int, len(nums))
	copy(numsCopy, nums)

	k := ChunkCount(len(numsCopy))
	chunks := SplitChunks(numsCopy, k)
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. (grade 10)
func ParseNumbers(text string) ([]int, error) {
	var nums []int
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}
		nums = append(nums, n)
	}
	return nums, nil
}
