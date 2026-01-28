

- Implement stack using queues : 



## 1. using two queues : 



### Real-World Analogy
Imagine:
- A **stack of plates** (stack)
- But you’re forced to use a **conveyor belt** (queue)
To remove the _last_ plate:
- You move all plates **except the last** onto another belt
- Take the last one
- Move everything back

That’s exactly what your solution does.


### Idea

- Always push into `mainQ`
- For `pop()` or `top()`:
    - Move `n-1` elements to `q2`
    - Handle last element
    - Swap queues

This is a **valid and standard solution**.

---

### 🪜 Step-by-Step Algorithm (Two Queues)
#### `push(x)`
1. Push `x` into `mainQ`

#### `pop()`
1. While `mainQ` has more than one element:
    - Move front of `mainQ` → `q2`
2. Remove last remaining element from `mainQ`
3. Swap `mainQ` and `q2`
4. Return removed element

#### `top()`
1. Same as `pop`, but:
    - Reinsert the last element into `q2`
2. Swap queues
3. Return top element
#### `empty()`
- Check if `mainQ` is empty


```go
type MyStack struct {
	mainQ *list.List
	q2    *list.List
}

func Constructor() MyStack {
	return MyStack{
		mainQ: list.New(),
		q2:    list.New(),
	}
}

func (this *MyStack) Push(x int) {
	this.mainQ.PushBack(x)
}

func (this *MyStack) Pop() int {
	for this.mainQ.Len() != 1 {
		e := this.mainQ.Remove(this.mainQ.Front()).(int)
		this.q2.PushBack(e)
	}

	e := this.mainQ.Remove(this.mainQ.Front()).(int)
	this.mainQ, this.q2 = this.q2, this.mainQ
	return e
}

func (this *MyStack) Top() int {
	for this.mainQ.Len() != 1 {
		e := this.mainQ.Remove(this.mainQ.Front()).(int)
		this.q2.PushBack(e)
	}

	e := this.mainQ.Remove(this.mainQ.Front()).(int)
	this.q2.PushBack(e)
	this.mainQ, this.q2 = this.q2, this.mainQ
	return e
}

func (this *MyStack) Empty() bool {
	return this.mainQ.Len() == 0
}
```

|Operation|Time|Space|
|---|---|---|
|push|O(1)|O(n)|
|pop|O(n)|O(n)|
|top|O(n)|O(n)|
|empty|O(1)|O(1)|

## 2. Using one queue : 


### 💡 Key Insight (1 Queue Trick)

When pushing:
- Insert element
- Rotate queue so **new element comes to front**
This makes:
- `pop()` → O(1)
- `top()` → O(1)

---

### 🪜 Step-by-Step Algorithm (One Queue)

#### `push(x)`
1. Push `x` into queue
2. Rotate queue `(size-1)` times:
    - Pop front → push back
#### `pop()`

- Remove front
#### `top()`
- Peek front
#### `empty()`
- Check size


```go
package main

import "container/list"

type MyStack struct {
	q *list.List
}

func Constructor() MyStack {
	return MyStack{
		q: list.New(),
	}
}

// Push element x onto stack
func (this *MyStack) Push(x int) {
	this.q.PushBack(x)

	// Rotate the queue so new element comes to front
	for i := 0; i < this.q.Len()-1; i++ {
		e := this.q.Remove(this.q.Front())
		this.q.PushBack(e)
	}
}

// Removes the element on top of the stack
func (this *MyStack) Pop() int {
	return this.q.Remove(this.q.Front()).(int)
}

// Get the top element
func (this *MyStack) Top() int {
	return this.q.Front().Value.(int)
}

// Returns whether the stack is empty
func (this *MyStack) Empty() bool {
	return this.q.Len() == 0
}
```