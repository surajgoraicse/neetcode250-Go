
## Min Stack : 


## Approaches : 

### 1. Two stacks : 

- One stack for values and other for minimum.


### 2. One stack : 

Each node in the stack will store:
1. The **value**
2. The **minimum value till this node**
3. Pointer to the **previous node (stack top below it)**
So:
- Every node _remembers the minimum up to itself_
- When we pop → previous node automatically restores the old minimum
- `getMin()` is always **O(1)**

#### 📝 Step-by-Step Algorithm (Descriptive)

- Data Structure
	Each stack node contains:
	- `val` → actual value
	- `min` → minimum value till this node
	- `prev` → pointer to previous node

- `Push(val)`
	1. If stack is empty:
	    - `min = val`
	2. Else:
	    - `min = min(val, top.min)`
	3. Create new node
	4. Point it to old top
	5. Update top

- `Pop()`
	1. Move top to `top.prev`
	
- `Top()`
	- Return `top.val`

- `GetMin()`
	- Return `top.min`

```go
type Node struct {
	val  int   // actual value
	min  int   // minimum till this node
	prev *Node // pointer to previous stack node
}

type MinStack struct {
	top *Node // top of the stack
}

// Constructor initializes an empty stack
func Constructor() MinStack {
	return MinStack{top: nil}
}

// Push inserts a value into the stack
func (this *MinStack) Push(val int) {

	// If stack is empty, min is the value itself
	if this.top == nil {
		this.top = &Node{
			val:  val,
			min:  val,
			prev: nil,
		}
		return
	}

	// Compute new minimum
	currentMin := this.top.min
	if val < currentMin {
		currentMin = val
	}

	// Create new node and link to previous top
	this.top = &Node{
		val:  val,
		min:  currentMin,
		prev: this.top,
	}
}

// Pop removes the top element
func (this *MinStack) Pop() {
	// Stack is guaranteed non-empty by problem constraints
	this.top = this.top.prev
}

// Top returns the top element
func (this *MinStack) Top() int {
	return this.top.val
}

// GetMin returns the minimum element
func (this *MinStack) GetMin() int {
	return this.top.min
}

```
### 3. Using slice : 

- slices are fast so use slice to implement stack.
- use two slices
	1. store values : 
	2. store current minimums

#### Push(val):
1. Push `val` into `stack`
2. If `minStack` empty → push `val`
3. Else push `min(val, minStack.top)`
#### Pop():
1. Pop from `stack`
2. Pop from `minStack`
#### Top():
- Return `stack.top`
#### `GetMin()`:
- Return `minStack.top`

```go
type MinStack struct {
	stack    []int // stores actual values
	minStack []int // stores minimum till each index
}

// Constructor initializes empty stacks
func Constructor() MinStack {
	return MinStack{
		stack:    make([]int, 0),
		minStack: make([]int, 0),
	}
}

// Push inserts a value and updates minimum
func (this *MinStack) Push(val int) {
	this.stack = append(this.stack, val)

	// If minStack is empty, val is the minimum
	if len(this.minStack) == 0 {
		this.minStack = append(this.minStack, val)
		return
	}

	// Store the minimum till now
	currentMin := this.minStack[len(this.minStack)-1]
	if val < currentMin {
		this.minStack = append(this.minStack, val)
	} else {
		this.minStack = append(this.minStack, currentMin)
	}
}

// Pop removes the top element
func (this *MinStack) Pop() {
	this.stack = this.stack[:len(this.stack)-1]
	this.minStack = this.minStack[:len(this.minStack)-1]
}

// Top returns the top element
func (this *MinStack) Top() int {
	return this.stack[len(this.stack)-1]
}

// GetMin returns the current minimum
func (this *MinStack) GetMin() int {
	return this.minStack[len(this.minStack)-1]
}

```

