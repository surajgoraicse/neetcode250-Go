package main

import "fmt"

type Element struct {
	span  int
	value int
}

type StockSpanner struct {
	stack []*Element
}

func Constructor() StockSpanner {
	return StockSpanner{
		stack: make([]*Element, 0),
	}
}

// for the fist price length of stack == 0 or index == 0, return 1 and insert into stack
// if price is less the the prev number : simply return 1 and insert into stack
// if price is greater or equal
//		- add the span of all the top element
//		-  pop the top element in the stack until the price is greater than the top and len(stack ) > 0
//		- insert the new element in the stack with span = sum + 1
// 		- return span

func (this *StockSpanner) Next(price int) int {
	// create a new element for the stack
	e := &Element{
		value: price,
		span:  1,
	}
	// insert element if stack is empty : in case of the first price
	if len(this.stack) == 0 {
		this.stack = append(this.stack, e)
		return 1
	}
	// if the price is smaller than the top , simply insert it into the stack
	if price < this.stack[len(this.stack)-1].value {
		this.stack = append(this.stack, e)
		return 1
	} else {
		count := 0
		for len(this.stack) > 0 && this.stack[len(this.stack)-1].value <= price {
			count += this.stack[len(this.stack)-1].span // incerase count
			this.stack = this.stack[:len(this.stack)-1] // pop
		}
		e.span = count + 1
		this.stack = append(this.stack, e)
		return e.span
	}
}

/**
 * Your StockSpanner object will be instantiated and called as such:
 * obj := Constructor()
 * param1 := obj.Next(price)
 */

func main() {
	s := Constructor()
	fmt.Println(s.Next(100))
	fmt.Println(s.Next(101))
	fmt.Println(s.Next(102))
	fmt.Println(s.Next(103))
}
