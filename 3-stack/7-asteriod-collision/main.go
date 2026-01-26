package main

func handleCollision(val int, stack []int) {
	n := len(stack)
	if val < 0 {

	}
}

func asteroidCollision(asteroids []int) []int {
	stack := make([]int, 0, len(asteroids))

	for _, v := range asteroids {
		n := len(stack)
		if v < 0 && stack[n-1] < 0 || v > 0 && stack[n-1] > 0 {
			stack = append(stack, v)
		}else {
			handleCollision()
		}

		if v > 0 {

		} else {

		}
	}

}

func main() {

}
