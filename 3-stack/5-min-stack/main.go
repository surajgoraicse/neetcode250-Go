package main

import "fmt"

func main() {
	s := Constructor()
	s.Push(1)
	s.Push(2)
	s.Push(0)
	a := s.GetMin()
	fmt.Println(a)
	s.Pop()
	b := s.Top()
	fmt.Println(b)
	c := s.GetMin()
	fmt.Println(c)

}
