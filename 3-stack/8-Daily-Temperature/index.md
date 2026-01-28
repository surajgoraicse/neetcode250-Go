
## Daily Temperatures : 739

You are given an array of integers `temperatures` where `temperatures[i]` represents the daily temperatures on the `ith` day.

Return an array `result` where `result[i]` is the number of days after the `ith` day before a warmer temperature appears on a future day. If there is no day in the future where a warmer temperature will appear for the `ith` day, set `result[i]` to `0` instead.

**Example 1:**

```java
Input: temperatures = [30,38,30,36,35,40,28]

Output: [1,4,1,2,1,0,0]
```

**Example 2:**

```java
Input: temperatures = [22,21,20]

Output: [0,0,0]
```


## Solution 


### 1. Brute Force : 

- Iterate through the array :
	- Pic a number and find the next bigger number in a nested loop.
		- If found the insert the count in `ans` array
		- Else put 0
	- Return the answer array.


```go
func dailyTemperatures(temperatures []int) []int {
	n := len(temperatures)
	ans := make([]int, n) // all initialized to zero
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
```


### 2. Optimal solution : stack 


Before jumping into code, ask yourself:
1. How do we **split directories** cleanly when there are multiple `/`?
2. How do we handle `".."` when we’re already at root?


### High-level Idea

1. Split the path by `/`
2. Process each token:
    - `""` → ignore (caused by `//`)
    - `"."` → ignore
    - `".."` → pop from stack (if possible)
    - else → valid directory, push to stack
3. Join stack back with `/`

---

## 🪜 Step-by-Step Algorithm (Descriptive)

1. Create an empty stack of strings
2. Split the input path using `/`
3. For each part:
    - If empty or `"."` → skip
    - If `".."`:
        - Pop stack **only if stack is not empty**
    - Else:
        - Push directory name into stack
4. Join stack elements with `/`
5. Add leading `/`
6. Return result

```go
package main

import (
	"strings"
)

// simplifyPath converts a Unix-style path into its canonical form
func simplifyPath(path string) string {
	// Stack to store valid directory names
	stack := make([]string, 0)

	// Split the path by '/'
	parts := strings.Split(path, "/")

	for _, part := range parts {

		// Case 1: Ignore empty parts and current directory
		if part == "" || part == "." {
			continue
		}

		// Case 2: Parent directory - pop if possible
		if part == ".." {
			if len(stack) > 0 {
				stack = stack[:len(stack)-1] // go one directory up
			}
			continue
		}

		// Case 3: Valid directory name
		stack = append(stack, part)
	}

	// Join all valid directories with '/'
	return "/" + strings.Join(stack, "/")
}
```