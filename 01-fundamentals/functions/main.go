package main

import "fmt"

func greet(name string) {
    fmt.Println("Hello", name ,"Developer")
}

func calculateTotal(price int, quantity int) int {
	return price * quantity
}




func main() {
    greet("Hotles")

		fmt.Println("=== Multiple Parameters ===")
		total := calculateTotal(50000, 3)
		fmt.Println("=== Return Value ===")
		fmt.Println("Total:", total)


}



