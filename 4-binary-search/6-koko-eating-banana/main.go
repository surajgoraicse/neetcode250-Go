package main

import "fmt"

func findMax(arr []int) int {
	m := arr[0]
	for _, v := range arr {
		if v > m {
			m = v
		}
	}
	return m
}

func calcTime(arr []int, rate int) int {
	t := 0
	for _, v := range arr {
		calc := v / rate
		if v%rate != 0 {
			calc += 1
		}
		t += calc
	}
	return t
}

func minEatingSpeed(piles []int, h int) int {
	max := findMax(piles)
	var (
		low  = 1
		high = max
		ans  = max
	)

	for low <= high {
		mid := low + (high-low)/2
		t := calcTime(piles, mid)
		if t <= h {
			ans = mid
			high = mid - 1
		} else {
			low = mid + 1
		}
	}
	return ans
}
func main() {
	ans := minEatingSpeed([]int{1, 4, 3, 2}, 9)
	fmt.Println(ans)
}
