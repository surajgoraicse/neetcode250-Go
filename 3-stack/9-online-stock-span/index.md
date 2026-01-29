


## 1. Brute Force : 

For each `next(price)`:
- Start from today
- Move backward
- Count days until you find a price **greater than today**


## 2. Monotonic stack : 

For each price:
- We only care about the **nearest previous greater price**
- All smaller or equal prices before it can be **merged**


- Each element says : 
	- I know how many elements are smaller than me.
	- So to find the span of any element : ask it to the top element in the stack. Keep counting until the element value is less than the price.
	- Also pop the element as the new element will have the latest span value.
```go
(price, span)
```

### Step-by-step algorithm of the code

1. Maintain a stack of `(price, span)`
2. On each `next()`:
    1. If it is the first value (stack will be empty) 
	    - push it into the stack and return 1
    2. If the price is less than the stack top value:
	    - simply push it into the stack and return 1
	3. If price is greater or equal : 
		- Count the span of all the top elements of the stack until a greater number appers. Also pop the top element.
		    - ie, Accumulate spans and pop the top
		- Add the new element into the stack with span = sum + 1
		- return the span value

### Example : 

Prices: `100, 80, 60, 70, 60, 75, 85`

```go
stack = []  // stack is empty : case 1
span = 1
push (100,1)

return 1


push (80,1)  // case 2: price is less than top
return 1


push (60,1)   // case 2: price is less than top
return 1


span = 1 + 1 = 2
push (70,2)  // case 3: 
return 2


push (60,1)   // case 2
return 1


push (85,6)  // case 3:
return 6

output : [1,1,1,2,1,4,6]
```

### code : 

```go
type Pair struct {
    price int
    span  int
}

type StockSpanner struct {
    stack []Pair
}

func Constructor() StockSpanner {
    return StockSpanner{
        stack: []Pair{},
    }
}

func (s *StockSpanner) Next(price int) int {
    span := 1

    for len(s.stack) > 0 && s.stack[len(s.stack)-1].price <= price {
        top := s.stack[len(s.stack)-1]
        span += top.span
        s.stack = s.stack[:len(s.stack)-1]
    }

    s.stack = append(s.stack, Pair{price, span})
    return span
}
```