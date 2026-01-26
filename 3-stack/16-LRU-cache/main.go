package main

import (
	"fmt"
	"neetcode/cache"
)

func main() {
	cache := cache.Constructor(10)
	val1 := cache.Get(10)
	fmt.Println(val1)
	cache.Put(10, 10)
	val2 := cache.Get(10)
	fmt.Println(val2)

	for i := range 12 {
		cache.Put(i, i)
	}
	for i := range 5 {
		fmt.Println(cache.Get(i))
	}

}
