package MultiplicationTable

import "fmt"

func PrintTable(n int) [][]int {
	var result [][]int
	for i := 1; i <= n; i++ {
		for j := 1; j <= i; j++ {
			fmt.Print(i, "*", j, "=", i*j, " ")
		}
		fmt.Println()
	}
	return result
}
