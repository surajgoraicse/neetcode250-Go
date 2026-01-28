package main

import "fmt"

func dailyTemperatures(temperatures []int) []int {
	n := len(temperatures)
	ans := make([]int, n)
	for i, v := range temperatures {
		count := 0
		for j := i + 1; j < n; j++ {
			count++
			if temperatures[j] > v {
				ans[i] = count
				break
			}
		}
	}
	return ans
}

func main() {
	temp := []int{30, 38, 30, 36, 35, 40, 28}
	ans := dailyTemperatures(temp)
	fmt.Println(ans)
}
