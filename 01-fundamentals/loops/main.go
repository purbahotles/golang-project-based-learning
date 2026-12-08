package main

import "fmt"

func main() {

	i := 1 //	Deklarasi sekaligus inisialisasi

fmt.Println("=== For Loop ===")

for i = 1; i <= 5; i++ {
    fmt.Println(i)
}



fmt.Println("=== While Loop ===")

i = 1 //Mengubah nilai variabel yang sudah ada

for i <= 5 {
    fmt.Println(i)
    i++
}

	
}
