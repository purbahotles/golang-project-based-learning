package main

import "fmt"

func main() {
    // Explicit Type Declaration
    var name string = "Hotles"
    var age int = 28
    var height float64 = 170.5
    var isDeveloper bool = true

    fmt.Println("=== Explicit Declaration ===")
    fmt.Println(name)
    fmt.Println(age)
    fmt.Println(height)
    fmt.Println(isDeveloper)

    // Type Inference
    developerName := "Hotles"
    developerAge := 28
    developerHeight := 170.5
    developerStatus := true

    fmt.Println("\n=== Type Inference ===")
    fmt.Printf("Name: %T\n", developerName)
    fmt.Printf("Age: %T\n", developerAge)
    fmt.Printf("Height: %T\n", developerHeight)
    fmt.Printf("Developer: %T\n", developerStatus)
}
