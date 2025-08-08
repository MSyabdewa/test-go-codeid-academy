package main

import "fmt"

func main() {
	var n int
	fmt.Print("Masukkan angka: ")
	fmt.Scan(&n)

	for i := 0; i < n; i++ {
		if i%2 == 0 {
			for j := 2; j <= n; j += 2 {
				fmt.Print("-", j)
			}
			if n%2 == 0 {
				fmt.Print("-")
			}
		} else {
			for j := 1; j <= n; j += 2 {
				fmt.Print(j)
				if j < n {
					fmt.Print("-")
				}
			}
		}
		fmt.Println()
	}
}
