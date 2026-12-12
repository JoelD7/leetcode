package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCarFleet(t *testing.T) {
	t.Run("example 1: multiple fleets meeting mid-way and at target", func(t *testing.T) {
		assert.Equal(t, 3, carFleet(12, []int{10, 8, 0, 5, 3}, []int{2, 4, 1, 1, 3}))
	})

	t.Run("example 2: single car", func(t *testing.T) {
		assert.Equal(t, 1, carFleet(10, []int{3}, []int{3}))
	})

	t.Run("example 3: all cars merge into one fleet", func(t *testing.T) {
		assert.Equal(t, 1, carFleet(100, []int{0, 2, 4}, []int{4, 2, 1}))
	})

	t.Run("no cars catch up", func(t *testing.T) {
		assert.Equal(t, 4, carFleet(10, []int{6, 4, 2, 0}, []int{4, 3, 2, 1}))
	})

	t.Run("all cars have the same speed", func(t *testing.T) {
		assert.Equal(t, 4, carFleet(20, []int{0, 5, 10, 15}, []int{5, 5, 5, 5}))
	})

	t.Run("all cars meet exactly at target", func(t *testing.T) {
		assert.Equal(t, 1, carFleet(10, []int{8, 6, 4}, []int{1, 2, 3}))
	})

	t.Run("non-integer arrival time prevents merge", func(t *testing.T) {
		assert.Equal(t, 2, carFleet(10, []int{6, 8}, []int{3, 2}))
	})

	t.Run("fast rear cars blocked by slow front car", func(t *testing.T) {
		assert.Equal(t, 2, carFleet(15, []int{2, 10, 5, 0}, []int{10, 1, 5, 1}))
	})

	t.Run("large target and speed values merging at target", func(t *testing.T) {
		assert.Equal(t, 1, carFleet(1000000, []int{0, 500000}, []int{1000000, 500000}))
	})
}
