


## solution : 

High-level idea:
	1. Traverse tokens left → right
	2. If token is a number → push to stack
	3. If token is an operator:
	    - Pop **two** elements
	    - Apply operator
	    - Push result back
	4. Final stack element = answer


```go
["4","13","5","/","+"]


4     → [4]
13    → [4, 13]
5     → [4, 13, 5]
"/"   → 13 / 5 = 2 → [4, 2]
"+"   → 4 + 2 = 6  → [6]
```


```go
func evalRPN(tokens []string) int {

	// Stack to store operands
	stack := make([]int, 0, len(tokens))

	for _, token := range tokens {

		switch token {

		case "+", "-", "*", "/":
			// Pop last two operands
			b := stack[len(stack)-1]
			a := stack[len(stack)-2]
			stack = stack[:len(stack)-2]

			var res int
			switch token {
			case "+":
				res = a + b
			case "-":
				res = a - b
			case "*":
				res = a * b
			case "/":
				res = a / b // truncates toward zero
			}

			// Push result back
			stack = append(stack, res)

		default:
			// Token is a number
			val, _ := strconv.Atoi(token)
			stack = append(stack, val)
		}
	}

	// Final result
	return stack[0]
}
```