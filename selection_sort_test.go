package main

import (
	"slices"
	"testing"
)

func TestSelectionSort(t *testing.T) {
	t.Run("test default array sorting", func(t *testing.T) {
		arr := []int{5, 1, 7, 9, 2}
		want := []int{1, 2, 5, 7, 9}
		sut := make([]int, len(arr))
		copy(sut, arr)

		got := selectionSort(arr)

		if !slices.Equal(want, got) {
			t.Errorf("Got %v but want %v", got, want)
		}
	})

	t.Run("test empty array sorting", func(t *testing.T) {
		arr := []int{}
		want := []int{}
		sut := make([]int, len(arr))
		copy(sut, arr)

		got := selectionSort(arr)

		if !slices.Equal(want, got) {
			t.Errorf("Got %v but want %v", got, want)
		}
	})

	t.Run("test array with one value sorting", func(t *testing.T) {
		arr := []int{4}
		want := []int{4}
		sut := make([]int, len(arr))
		copy(sut, arr)

		got := selectionSort(arr)

		if !slices.Equal(want, got) {
			t.Errorf("Got %v but want %v", got, want)
		}
	})

	t.Run("test already sorted array sorting", func(t *testing.T) {
		arr := []int{1, 2, 5, 7, 9}
		want := []int{1, 2, 5, 7, 9}
		sut := make([]int, len(arr))
		copy(sut, arr)

		got := selectionSort(arr)

		if !slices.Equal(want, got) {
			t.Errorf("Got %v but want %v", got, want)
		}
	})

	t.Run("test array with negativ numbers sorting", func(t *testing.T) {
		arr := []int{1, -2, 5, 7, -9}
		want := []int{-9, -2, 1, 5, 7}
		sut := make([]int, len(arr))
		copy(sut, arr)

		got := selectionSort(arr)

		if !slices.Equal(want, got) {
			t.Errorf("Got %v but want %v", got, want)
		}
	})
}
