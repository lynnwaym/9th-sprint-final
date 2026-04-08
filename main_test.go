package main

// Пишите тесты в этом файле
import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateRandomElements(t *testing.T) {

	sizes := []int{100, 0, -1, 1, 100000}
	expected := []int{100, 0, 0, 1, 100000}

	for i, size := range sizes {
		result := generateRandomElements(size)
		require.Len(t, result, expected[i])
	}
	different := false
	array := generateRandomElements(100)
	prev := array[0]
	for _, v := range array[1:] {
		if prev != v {
			different = true
		}
	}
	require.True(t, different)
}

func TestMaximum(t *testing.T) {
	type testCase struct {
		data     []int
		expected int
	}

	testCases := []testCase{
		{[]int{-1}, 0},
		{[]int{0}, 0},
		{[]int{1243, 12312312, 1232}, 12312312},
		{[]int{-1, 0, 1}, 0},
		{[]int{}, 0},
	}
	for _, tc := range testCases {
		max := maximum(tc.data)
		assert.Equal(t, tc.expected, max)
	}
}

func TestMaxChunks(t *testing.T) {
	type testCase struct {
		data     []int
		expected int
	}

	testCases := []testCase{
		{[]int{7, 2, 3, 4, 5, 6, 123123, 8, 9, 1, 2, 3}, 123123},
		{[]int{0, 0, 0, 0, 1, 3, 0, 0, 0, 0}, 3},
		{[]int{0, 0, 0, 0, 0, 0, 0, 0}, 0},
		{[]int{2, 0, 11, 0, 5}, 11},
		{[]int{1243, 12312312, 1232, 123, 21, 323, 23, 2, 1, 3}, 12312312},
		{[]int{-1, 0, 1}, 0},
		{[]int{}, 0},
	}

	for _, tc := range testCases {
		max := maxChunks(tc.data)
		assert.Equal(t, tc.expected, max)
	}

}
