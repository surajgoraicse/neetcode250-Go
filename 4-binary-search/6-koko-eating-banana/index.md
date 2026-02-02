

## solution : 


Observations:

- If Koko eats **faster**, total hours needed **decrease**.
- If she eats **slower**, total hours needed **increase**.
- This monotonic behavior → perfect for **binary search**.




```go
package main

import "fmt"

// findMax returns the maximum element from an integer slice.
// Used to determine the upper bound for binary search.
func findMax(arr []int) int {
	maxVal := arr[0]
	for _, v := range arr {
		if v > maxVal {
			maxVal = v
		}
	}
	return maxVal
}

// calcTime calculates total hours required to eat all piles
// at a given eating speed (rate).
//
// For each pile:
//   hours = ceil(pile / rate)
// We use: (pile + rate - 1) / rate  -> integer ceiling division
func calcTime(arr []int, rate int) int {
	totalHours := 0

	for _, bananas := range arr {
		// Ceiling division
		hours := (bananas + rate - 1) / rate
		totalHours += hours
	}

	return totalHours
}

// minEatingSpeed finds the minimum integer speed k such that
// Koko can finish all bananas within h hours.
func minEatingSpeed(piles []int, h int) int {

	// Search space:
	// Minimum speed = 1
	// Maximum speed = largest pile
	low := 1
	high := findMax(piles)

	answer := high

	// Binary search on eating speed
	for low <= high {
		mid := low + (high-low)/2 // candidate speed

		// Calculate hours needed at this speed
		requiredHours := calcTime(piles, mid)

		if requiredHours <= h {
			// Speed is sufficient, try smaller speed
			answer = mid
			high = mid - 1
		} else {
			// Too slow, need higher speed
			low = mid + 1
		}
	}

	return answer
}

func main() {
	piles := []int{3, 6, 7, 11}
	h := 8

	result := minEatingSpeed(piles, h)
	fmt.Println("Minimum eating speed:", result)
}
```