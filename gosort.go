// Daiguin Millogo 260ADB180
// Resources used: AI (Claude) : <https://claude.ai/share/954ded1d-dd25-44c6-96ef-b3fa91144055>

package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

const (
	StudentName    = "Daiguin"
	StudentSurname = "Millogo"
	StudentID      = "260ADB180"
)

func ChunkCount(n int) int {
	k := int(math.Ceil(math.Sqrt(float64(n))))
	if k < 4 {
		k = 4
	}
	return k
}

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
				next = append(next, chunks[i])
			}
		}
		chunks = next
	}
	return MergeTwo(chunks[0], nil)
}

// AI (Claude): asked how to run one goroutine per chunk, wait for all of them, and avoid loop variable / race issues.
//
//	Used to verify WaitGroup usage and passing chunk explicitly to the goroutine.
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

// AI (Claude): asked about shared backing arrays when slicing nums and why copying nums first is needed.
//
//	Used to confirm copying nums before splitting and sorting.
func ConcurrentSort(nums []int) []int {
	numsCopy := make([]int, len(nums))
	copy(numsCopy, nums)

	k := ChunkCount(len(numsCopy))
	chunks := SplitChunks(numsCopy, k)
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// AI (Claude): asked about edge cases in line parsing, whitespace/CRLF trimming, and error line numbering.
//
//	Used to double-check line numbering and invalid line error formatting.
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
