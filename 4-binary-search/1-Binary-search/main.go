package main

import "fmt"

func search(nums []int, target int) int {
	var (
		l = 0
		r = len(nums) - 1
	)
	for l <= r {
		mid := l + (r-l)/2
		if nums[mid] == target {
			return target
		} else if nums[mid] > target {
			r = mid - 1
		} else {
			l = mid + 1
		}
	}
	return -1
}

func main() {
	arr := []int{-1, 0, 2, 4, 6, 8}
	ans := search(arr, 4)
	fmt.Println(ans)

}
