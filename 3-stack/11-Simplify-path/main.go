package main

import (
	"fmt"
	"strings"
)

func simplifyPath(path string) string {
	stack := make([]string, 0)
	var str strings.Builder
	path += "/"
	for _, v := range path {
		if v == '/' {
			switch str.String() {
			case "":
			case ".":
				str.Reset()
			case "..":
				str.Reset()
				if len(stack) > 0 {
					stack = stack[:len(stack)-1]
				}
			default:
				stack = append(stack, str.String())
				str.Reset()
			}
			continue
		}
		str.WriteRune(v)
	}
	if str.Len() != 0 {
		stack = append(stack, str.String())
	}
	ans := strings.Join(stack, "/")
	return "/" + ans

}

func main() {
	// path1 := "/..//_home/a/b/..///"
	path2 := "/a//b////c/d//././/.."
	ans := simplifyPath(path2)
	fmt.Println(ans)

}
