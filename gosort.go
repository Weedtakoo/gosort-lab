// Ziya Pirizada 251ADB128
// Resources used: ChatGPT, [https://chatgpt.com/share/6b1f18f0-24e0-83ed-9dc6-c7c2dc080ea2]
// Prompt for the five changes marked ChatGPT below: "I understood it. Now let's fix it"

package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

const (
	StudentName    = "Ziya"
	StudentSurname = "Pirizada"
	StudentID      = "251ADB128"
)

func ChunkCount(n int) int {
	k := int(math.Sqrt(float64(n)))
	if k < 4 {
		return 4
	}
	// Round up if k squared still falls short of n. (ChatGPT)
	if k*k < n {
		k++
	}
	return k
}

func SplitChunks(nums []int, k int) [][]int {
	chunks := make([][]int, k)
	size := len(nums) / k
	extra := len(nums) % k
	start := 0
	for i := range chunks {
		end := start + size
		// Give out the leftover numbers one per chunk starting from the front. (ChatGPT)
		if i < extra {
			end++
		}
		chunks[i] = nums[start:end:end]
		start = end
	}
	return chunks
}

func MergeTwo(a, b []int) []int {
	merged := make([]int, 0, len(a)+len(b))
	i, j := 0, 0

	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			merged = append(merged, a[i])
			i++
		} else {
			merged = append(merged, b[j])
			j++
		}
	}

	merged = append(merged, a[i:]...)
	merged = append(merged, b[j:]...)
	return merged
}

func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return []int{}
	}
	if len(chunks) == 1 {
		return MergeTwo(chunks[0], nil)
	}

	for len(chunks) > 1 {
		next := make([][]int, 0, (len(chunks)+1)/2)
		for i := 0; i+1 < len(chunks); i += 2 {
			next = append(next, MergeTwo(chunks[i], chunks[i+1]))
		}
		if len(chunks)%2 != 0 {
			next = append(next, chunks[len(chunks)-1])
		}
		chunks = next
	}

	return chunks[0]
}

func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup
	for _, chunk := range chunks {
		wg.Add(1)
		go func(chunk []int) {
			defer wg.Done()
			sortFn(chunk)
		}(chunk)
	}
	// Waiting inside the loop would sort the chunks one at a time. (ChatGPT)
	wg.Wait()
}

func ConcurrentSort(nums []int) []int {
	// Copy the input so sorting a chunk cannot change the caller's slice. (ChatGPT)
	numbers := make([]int, len(nums))
	copy(numbers, nums)
	chunks := SplitChunks(numbers, ChunkCount(len(nums)))
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

func ParseNumbers(text string) ([]int, error) {
	nums := []int{}
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		n, err := strconv.Atoi(line)
		if err != nil {
			// Convert the zero-based index to a one-based line number. (ChatGPT)
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}
		nums = append(nums, n)
	}
	return nums, nil
}
