package main

import (
	"slices"
	"testing"
)

func TestSelectionSort(t *testing.T) {
    // ARANGE
    arr := []int{4, 5, 1, 9, 7}
    t.Logf("Arr before test: %v", arr)
    sut := make([]int, 5)
    copy(sut, arr)

    // ACT
    got := selectionSort(sut)
    want := []int{1, 4, 5, 7, 9}

    // ASSERT
    if !slices.Equal(got, want) {
        t.Errorf("got %v want %v", got, want)
    }
    t.Logf("Arr after test: %v", arr)

}
