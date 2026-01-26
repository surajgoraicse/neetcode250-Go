package main

import (
	"container/list"
	"fmt"
	"os"
	"strconv"
)

func ParseInt(ch string) int {
	val, err := strconv.ParseInt(ch, 10, 32)
	if err != nil {
		fmt.Println("exit for : ", ch, err)
		os.Exit(1)
	}
	return int(val)
}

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
			val := ParseInt(v)
			li.PushBack(val)
		}
	}
	sum := 0
	for e := li.Front(); e != nil; e = e.Next() {
		sum += e.Value.(int)
	}
	return sum

}

func main() {
	str := []string{"15788", "25148", "-24609", "24869", "D", "-23282", "14614", "-2921", "C", "-26517", "1891", "C", "-18324", "+", "+", "-23184", "D", "-12585", "C", "D", "7308", "-11988", "-16148", "+", "8834", "+", "+", "D", "19519", "+", "11289", "+", "D", "C", "-13033", "D", "+", "-278", "-14043", "C", "-906", "C", "28518", "C", "-29295", "-22758", "-13872", "-20255", "29870", "-1104"}
	ans := calPoints(str)
	fmt.Println(ans)

	n, _ := strconv.Atoi("123123")
	fmt.Println(n)


}
