package main

import (
	"fmt"
	"strconv"
	"strings"
)

func generateString(n int, str string) string {
	var s strings.Builder
	for range n {
		s.WriteString(str)
	}
	return s.String()
}

func decodeString(s string) string {
	stack := make([]string, 0)

	for _, v := range s {
		ch := string(v)
		if ch != "]" {
			stack = append(stack, string(ch))
		} else {

			c := stack[len(stack)-1]
			str := ""
			for len(stack) > 0 && c != "[" {
				str = c + str
				stack = stack[:len(stack)-1]
				c = stack[len(stack)-1]
			}
			// remove the `[` bracket
			stack = stack[:len(stack)-1]

			// extract the value of repeat count
			n := ""
			c = ""
			for len(stack) > 0 {
				c = stack[len(stack)-1]
				if c < "0" || c > "9" {
					break
				}
				n = c + n
				stack = stack[:len(stack)-1]
			}
			// generate string
			num, _ := strconv.ParseInt(n, 10, 0)
			val := generateString(int(num), str)
			stack = append(stack, val)

		}

	}
	return strings.Join(stack, "")
}

func main() {
	str := "2[abc]3[cd]ef"
	ans := decodeString(str)
	fmt.Println(ans)
}
