
## Simplify Path : 71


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

