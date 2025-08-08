package main

import "fmt"

func main() {
	var n int
	fmt.Print("Masukkan angka: ")
	fmt.Scan(&n)

	for i := 0; i < n; i++ {
		if i%2 == 0 {
			for j := n; j >= 1; j-- {
				fmt.Print(j)
			}
		} else {
			for j := 1; j <= n; j++ {
				fmt.Print(j)
			}
		}
		fmt.Println()
	}
}
