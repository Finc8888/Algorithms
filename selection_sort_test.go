package main

import (
	"slices"
	"testing"
)

func TestSelectonSort(t *testing.T) {
    t.Run("default array", func(t *testing.T) {
        // ARANGE
        arr := []int {7, 8, 3, 5, 1}
        want := []int {1, 3, 5, 7, 8}
        sut := make([]int, len(arr))
        copy(sut, arr)

        // ACT
        got := selectionSort(sut)

        // ASERT
        if !slices.Equal(got, want) {
            t.Errorf("Got: %v, but want %v", got, want)
        }
    })

    t.Run("special array", func(t *testing.T) {
        // ARANGE
        arr := []int {7, 8, 1, 5, 3}
        want := []int {1, 3, 5, 7, 8}
        sut := make([]int, len(arr))
        copy(sut, arr)

        // ACT
        got := selectionSort(sut)

        // ASERT
        if !slices.Equal(got, want) {
            t.Errorf("Got: %v, but want %v", got, want)
        }
    })

    t.Run("revert array", func(t *testing.T) {
        // ARANGE
        arr := []int {9, 8, 7, 6, 5}
        want := []int {5, 6, 7, 8, 9}
        sut := make([]int, len(arr))
        copy(sut, arr)

        // ACT
        got := selectionSort(sut)

        // ASERT
        if !slices.Equal(got, want) {
            t.Errorf("Got: %v, but want %v", got, want)
        }
    })

    t.Run("already sorted array", func(t *testing.T) {
        // ARANGE
        arr := []int {5, 6, 7, 8, 9}
        want := []int {5, 6, 7, 8, 9}
        sut := make([]int, len(arr))
        copy(sut, arr)

        // ACT
        got := selectionSort(sut)

        // ASERT
        if !slices.Equal(got, want) {
            t.Errorf("Got: %v, but want %v", got, want)
        }
    })

    t.Run("checking array with one element", func(t *testing.T) {
        // ARANGE
        arr := []int {}
        want := []int {}
        sut := make([]int, len(arr))
        copy(sut, arr)

        // ACT
        got := selectionSort(sut)

        // ASERT
        if !slices.Equal(got, want) {
            t.Errorf("Got: %v, but want %v", got, want)
        }
    })

    t.Run("checking empty array", func(t *testing.T) {
        // ARANGE
        arr := []int {2}
        want := []int {2}
        sut := make([]int, len(arr))
        copy(sut, arr)

        // ACT
        got := selectionSort(sut)

        // ASERT
        if !slices.Equal(got, want) {
            t.Errorf("Got: %v, but want %v", got, want)
        }
    })

    t.Run("checking array with negative elements", func(t *testing.T) {
        // ARANGE
        arr := []int {2, -9, 0, 0}
        want := []int {-9, 0, 0, 2}
        sut := make([]int, len(arr))
        copy(sut, arr)

        // ACT
        got := selectionSort(sut)

        // ASERT
        if !slices.Equal(got, want) {
            t.Errorf("Got: %v, but want %v", got, want)
        }
    })

    t.Run("checking array with negative elements", func(t *testing.T) {
        // ARANGE
        arr := []int {2, -9, 0, 0}
        want := []int {-9, 0, 0, 2}
        sut := make([]int, len(arr))
        copy(sut, arr)

        // ACT
        got := selectionSort(sut)

        // ASERT
        if !slices.Equal(got, want) {
            t.Errorf("Got: %v, but want %v", got, want)
        }
    })

    t.Run("same elements in array", func(t *testing.T) {
        // ARANGE
        arr := []int {2, 2, 2, 2}
        want := []int {2, 2, 2, 2}
        sut := make([]int, len(arr))
        copy(sut, arr)

        // ACT
        got := selectionSort(sut)

        // ASERT
        if !slices.Equal(got, want) {
            t.Errorf("Got: %v, but want %v", got, want)
        }
    })
}
