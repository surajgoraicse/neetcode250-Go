package main

import (
	"fmt"
	"strconv"
)

/*



 */

func evalRPN(tokens []string) int {

	stack := make([]int, 0, len(tokens))

	for _, v := range tokens {
		switch v {
		case "+":
			n := len(stack)
			last := stack[n-1]
			secondLast := stack[n-2]
			stack = append(stack[:n-2], last+secondLast)
		case "-":
			n := len(stack)
			last := stack[n-1]
			secondLast := stack[n-2]
			stack = append(stack[:n-2], secondLast-last)
		case "*":
			n := len(stack)
			last := stack[n-1]
			secondLast := stack[n-2]
			stack = append(stack[:n-2], last*secondLast)
		case "/":
			n := len(stack)
			last := stack[n-1]
			secondLast := stack[n-2]
			stack = append(stack[:n-2], secondLast/last)
		default:
			val, _ := strconv.Atoi(v)
			stack = append(stack, val)
		}
	}

	return stack[0]
}

func main() {
	inp := []string{
		"1", "2", "+", "3", "*", "4", "-",
	}

	n := evalRPN(inp)
	fmt.Println(n)

}
