
## 394 Decode string

- `a2[c]` -> `acc`
- number can be multi digit also.
- use string builder for optimal string concatenation
- 

## Algorithm : 

- Initialize an empty stack of strings
- For each character in the string:
    - If not `]`, push it to stack
    - Else:
        1. Pop characters until `[` → get substring
        2. Pop digits → form number `k`
        3. Repeat substring `k` times
        4. Push result back to stack
- Join stack → final answer


## Imp : 

```go
func decodeString(s string) string {
	// Stack to store characters and partial results
	stack := make([]string, 0)

	for i := 0; i < len(s); i++ {
		ch := string(s[i])

		// If current character is not closing bracket, push to stack
		if ch != "]" {
			stack = append(stack, ch)
			continue
		}

		// Step 1: Extract encoded string inside brackets
		sub := ""
		for len(stack) > 0 && stack[len(stack)-1] != "[" {
			sub = stack[len(stack)-1] + sub
			stack = stack[:len(stack)-1]
		}

		// Remove the opening bracket '['
		stack = stack[:len(stack)-1]

		// Step 2: Extract the repeat count (can be multi-digit)
		k := 0
		base := 1
		for len(stack) > 0 {
			top := stack[len(stack)-1]
			if top[0] < '0' || top[0] > '9' {
				break
			}
			digit := int(top[0] - '0')
			k = digit*base + k
			base *= 10
			stack = stack[:len(stack)-1]
		}

		// Step 3: Repeat substring k times
		repeated := ""
		for j := 0; j < k; j++ {
			repeated += sub
		}

		// Step 4: Push back to stack
		stack = append(stack, repeated)
	}

	// Final decoded string
	return strings.Join(stack, "")
}
```



|Approach|Time Complexity|Space Complexity|
|---|---|---|
|Stack-based decoding|**O(n × k)** (output dependent)|**O(n)**|
