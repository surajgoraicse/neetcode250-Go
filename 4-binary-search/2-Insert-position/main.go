package main

func searchInsert(nums []int, target int) int {
	var (
		l = 0
		r = len(nums) - 1
	)
	for l <= r {
		mid := l + (r-l)/2
		if nums[mid] == target {
			return mid
		} else if target > nums[mid] {
			l = mid + 1
		} else {
			r = mid - 1
		}
	}
	return l

}

func main() {
	arr := []int{1, 3, 5, 6}
	ans := searchInsert(arr, 2)
	fmt.Println(ans)
}
