
## Baseball Game : 

### Step-by-Step Algorithm using stack

- Fundamentally this question should be solved using stack.
- We can also use slice (dynamic array) to solve this.

1. Initialize an empty stack of integers.
2. Traverse each operation:
    - If operation is a number → convert and push.
    - If `"C"` → pop last element.
    - If `"D"` → peek last, double it, push.
    - If `"+"` → peek last two, sum them, push.
3. After processing all operations, sum all values in the stack.
4. Return the sum.


```go
["5","2","C","D","+"]

[]        → "5" → [5]
[5]       → "2" → [5,2]
[5,2]     → "C" → [5]
[5]       → "D" → [5,10]
[5,10]    → "+" → [5,10,15]
```


### solution : 

```go
func calPoints(operations []string) int {
	li := list.New()

	for _, v := range operations {
		switch v {
		case "+":
			last := li.Back().Value.(int)
			secondLast := li.Back().Prev().Value.(int)
			li.PushBack(last + secondLast)
		case "D":
			last := li.Back().Value.(int)
			li.PushBack(2 * last)
		case "C":
			li.Remove(li.Back())
		default:
            val,_:=strconv.ParseInt(v, 10, 32)
			li.PushBack(int(val))
		}
	}
	sum := 0
	for e := li.Front(); e != nil; e = e.Next() {
		sum += e.Value.(int)
	}
	return sum
}
```


## using slice : 

- Slices are faster and simpler


```go
func calPoints(operations []string) int {
	// Stack to store valid scores
	stack := make([]int, 0)

	for _, op := range operations {

		switch op {

		case "+":
			// Sum of last two scores
			n := len(stack)
			sum := stack[n-1] + stack[n-2]
			stack = append(stack, sum)

		case "D":
			// Double the last score
			last := stack[len(stack)-1]
			stack = append(stack, 2*last)

		case "C":
			// Remove the last score
			stack = stack[:len(stack)-1]

		default:
			// Convert string to integer and push
			val, _ := strconv.Atoi(op)
			stack = append(stack, val)
		}
	}

	// Calculate total sum
	total := 0
	for _, v := range stack {
		total += v
	}

	return total
}
```