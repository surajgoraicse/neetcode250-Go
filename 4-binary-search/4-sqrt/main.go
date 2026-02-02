package main

import "sort"

func mySqrt(x int) int {
	if x == 0 || x == 1 {
		return x
	}
	i := 0
	for i <= x/2 {
		if i*i > x {
			break
		}
		i++
	}
	return i - 1
}
func main() {
	

 
}
