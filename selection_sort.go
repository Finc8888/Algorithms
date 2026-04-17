package main

// [3, 2, 1]
func selectionSort(arr []int) []int {
    n := len(arr)
    for i :=0; i < n - 1; i++ {
        minIndx := i
        for j := i + 1; j < n; j++ {
            // this is broken in testing case with special array
            // if arr[j] < arr[j - 1] {
            if arr[j] < arr[minIndx] {
                minIndx = j
            }
        }
        arr[minIndx], arr[i] = arr[i], arr[minIndx]
    }
    return arr
}
