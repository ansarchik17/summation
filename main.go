package main

import "fmt"

func main() {
	fmt.Println(Summation(8))
}

func Summation(n int) int {
	result := 0
	for i := 0; i <= n; i++ {
		result += i
	}
	return result
}
