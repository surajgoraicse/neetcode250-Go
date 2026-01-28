package main

import "container/list"

type MyStack struct {
	mainQ *list.List
}

func Constructor() MyStack {
	return MyStack{
		mainQ: list.New(),
	}
}

func (this *MyStack) Push(x int) {
	this.mainQ.PushBack(x)
	for range this.mainQ.Len() - 1 {
		e := this.mainQ.Remove(this.mainQ.Front())
		this.mainQ.PushBack(e)
	}
}

func (this *MyStack) Pop() int {
	return this.mainQ.Remove(this.mainQ.Front()).(int)
}

func (this *MyStack) Top() int {
	return this.mainQ.Front().Value.(int)
}

func (this *MyStack) Empty() bool {
	return this.mainQ.Len() == 0
}

/**
 * Your MyStack object will be instantiated and called as such:
 * obj := Constructor();
 * obj.Push(x);
 * param_2 := obj.Pop();
 * param_3 := obj.Top();
 * param_4 := obj.Empty();
 */

func main() {

}
