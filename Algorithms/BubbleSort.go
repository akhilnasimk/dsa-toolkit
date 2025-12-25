package algorithms

// BubbleSort sorts an integer slice in ascending order using the bubble sort algorithm.
func BubbleSort(arr []int) []int {
	n := len(arr)
	sortedArr := make([]int, n)
	copy(sortedArr, arr) // avoid modifying the original slice

	for i := 0; i < n-1; i++ {
		swapped := false
		for j := 0; j < n-i-1; j++ {
			if sortedArr[j] > sortedArr[j+1] {
				// swap
				sortedArr[j], sortedArr[j+1] = sortedArr[j+1], sortedArr[j]
				swapped = true
			}
		}
		// If no two elements were swapped by inner loop, array is sorted
		if !swapped {
			break
		}
	}
	return sortedArr
}

// BubbleSortDesc sorts an integer slice in descending order using the bubble sort algorithm.
func BubbleSortDesc(arr []int) []int {
	n := len(arr)
	sortedArr := make([]int, n)
	copy(sortedArr, arr)

	for i := 0; i < n-1; i++ {
		swapped := false
		for j := 0; j < n-i-1; j++ {
			if sortedArr[j] < sortedArr[j+1] {
				sortedArr[j], sortedArr[j+1] = sortedArr[j+1], sortedArr[j]
				swapped = true
			}
		}
		if !swapped {
			break
		}
	}
	return sortedArr
}