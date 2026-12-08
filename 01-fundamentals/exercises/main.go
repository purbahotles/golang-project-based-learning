
package main

import "fmt"

func main() {

	fmt.Println("=== EVENTORY GUEST MANAGEMENT ===")
	items := []string {
	"Andi",
	"Budi",
	"Citra",
	"Dimas",
	"Eka",
	"Fajar",
	"Gita",

	
}

// combine data

data := append(items, "Hendra", "Indra")


for index, guest := range data {
	guests(index, guest)
}

fmt.Println("Total Guests:", len(data))

}


func guests(index int, guest string) {
	fmt.Printf("%d. %s\n", index+1, guest)
}

