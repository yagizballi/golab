// Yagiz BALLI 251ADB060
// Resources used: OpenAI Codex; In this assignment, I used AI only to understand the errors I encountered while implementing the algorithm I designed and to develop solutions to those errors. The assignment does not contain any directly AI-generated code.

package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "Yagiz"
	StudentSurname = "BALLI"
	StudentID      = "251ADB060"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
func ChunkCount(n int) int {
	if n <= 16 {
		return 4
	}

	low, high := 4, n

	for low < high {
		mid := low + (high-low)/2

		needed := n / mid
		if n%mid != 0 {
			needed++
		}

		if mid >= needed {
			high = mid
		} else {
			low = mid + 1
		}
	}

	return low
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
func SplitChunks(nums []int, k int) [][]int {
	chunks := make([][]int, k)
	baseSize := len(nums) / k
	extra := len(nums) % k
	start := 0

	for i := 0; i < k; i++ {
		size := baseSize
		if i < extra {
			size++
		}

		end := start + size
		chunks[i] = nums[start:end:end]
		start = end
	}

	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
func MergeTwo(a, b []int) []int {
	result := make([]int, 0, len(a)+len(b))
	i, j := 0, 0

	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}

	result = append(result, a[i:]...)
	result = append(result, b[j:]...)

	return result
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return []int{}
	}

	current := make([][]int, len(chunks))
	copy(current, chunks)

	for len(current) > 1 {
		next := make([][]int, 0, len(current)/2+len(current)%2)

		for i := 0; i < len(current); i += 2 {
			if i+1 < len(current) {
				next = append(next, MergeTwo(current[i], current[i+1]))
			} else {
				next = append(next, current[i])
			}
		}

		current = next
	}

	return append([]int{}, current[0]...)
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup

	for _, chunk := range chunks {
		wg.Add(1)

		go func(part []int) {
			defer wg.Done()
			sortFn(part)
		}(chunk)
	}

	wg.Wait()
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
	copied := make([]int, len(nums))
	copy(copied, nums)

	k := ChunkCount(len(copied))
	chunks := SplitChunks(copied, k)

	SortChunks(chunks, SortChunk)

	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
func ParseNumbers(text string) ([]int, error) {
	var numbers []int

	for index, line := range strings.Split(text, "\n") {
		cleaned := strings.TrimSpace(line)

		if cleaned == "" {
			continue
		}

		number, err := strconv.Atoi(cleaned)
		if err != nil {
			return nil, fmt.Errorf(
				"line %d: invalid integer %q",
				index+1,
				cleaned,
			)
		}

		numbers = append(numbers, number)
	}

	return numbers, nil
}
