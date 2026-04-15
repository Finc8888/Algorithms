package main

func selectionSort (arr []int) []int {
    size := len(arr)
    for i :=0; i < size - 1; i++ {
        minIndx := i
        for j := i + 1; j < size; j++ {
            if arr[j] < arr[minIndx] {
                minIndx = j
            }
        }

        if i != minIndx {
            arr[i], arr[minIndx] = arr[minIndx], arr[i]
        }
    }
    return arr
}
