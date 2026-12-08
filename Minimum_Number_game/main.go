package main

func numberGame(nums []int) []int {

	arr := make([]int, 0)
	nums = InsertionSort(nums)

	for len(nums) >= 2 {
		arr = append(arr, nums[1])
		arr = append(arr, nums[0])
		nums = nums[2:]
	}
	return arr

}

func InsertionSort(arr []int) []int {
	for i := 1; i < len(arr); i++ {
		k := arr[i]
		j := i - 1
		for j >= 0 && arr[j] > k {
			arr[j+1] = arr[j]
			j = j - 1
		}
		arr[j+1] = k
	}
	return arr
}
