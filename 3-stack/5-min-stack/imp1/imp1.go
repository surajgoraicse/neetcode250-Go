package imp1

type Element struct {
	Value int
	next  *Element
	prev  *Element
	min   *Element
}

type MinStack struct {
	tail *Element
	head *Element
}

func Constructor() MinStack {
	return MinStack{
		tail: nil,
		head: nil,
	}
}
func (this *MinStack) Push(val int) {
	node := Element{
		Value: val,
		next:  nil,
		prev:  this.tail,
	}
	if this.head == nil {
		this.head = &node
		this.tail = &node
		node.min = &node
		return
	}

	this.tail.next = &node
	this.tail = &node
	if val < node.prev.min.Value {
		node.min = &node
	} else {
		node.min = node.prev.min
	}

}

func (this *MinStack) Pop() {
	newTail := this.tail.prev
	if newTail == nil {
		this.tail = nil
		this.head = nil
		return
	}
	newTail.next = nil
	this.tail.prev = nil
	this.tail = newTail
}

func (this *MinStack) Top() int {
	return this.tail.Value
}
func (this *MinStack) GetMin() int {
	return this.tail.min.Value
}
