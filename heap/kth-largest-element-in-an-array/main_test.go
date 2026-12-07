package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFindKthLargest(t *testing.T) {
	t.Run("example 1: basic unsorted array", func(t *testing.T) {
		assert.Equal(t, 5, findKthLargest([]int{3, 2, 1, 5, 6, 4}, 2))
	})

	t.Run("example 2: array with duplicate values", func(t *testing.T) {
		assert.Equal(t, 4, findKthLargest([]int{3, 2, 3, 1, 2, 4, 5, 5, 6}, 4))
	})

	t.Run("single element array", func(t *testing.T) {
		assert.Equal(t, 42, findKthLargest([]int{42}, 1))
	})

	t.Run("all elements identical", func(t *testing.T) {
		assert.Equal(t, 7, findKthLargest([]int{7, 7, 7, 7, 7}, 3))
	})

	t.Run("negative and mixed numbers", func(t *testing.T) {
		assert.Equal(t, -1, findKthLargest([]int{-1, -2, -3, -4, 0}, 2))
	})

	t.Run("k equals array length returns smallest", func(t *testing.T) {
		assert.Equal(t, 1, findKthLargest([]int{9, 3, 7, 1, 5}, 5))
	})
}
