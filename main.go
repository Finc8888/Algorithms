package main

import (
    "fmt"
)

func main() {
    arr := []int{4, 5, 1, 9, 7}
    res := selectionSort(arr)
    fmt.Printf("Sorted from %v arr is: %v\n", arr, res)
}
