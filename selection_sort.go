package main

func selectionSort(arr []int) []int {
	n := len(arr)

	for i := 0; i < n - 1; i++ {
		minIndx := i
		for j := i + 1; j < n; j++ {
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
