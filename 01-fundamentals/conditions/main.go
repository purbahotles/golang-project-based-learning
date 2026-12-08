package main

import "fmt"

func main() {
    plan := "premium"

    if plan == "basic" {
        fmt.Println("Maximum 2 members")
    } else if plan == "premium" {
        fmt.Println("Maximum 5 members")
    } else if plan == "luxury" {
        fmt.Println("Maximum 15 members")
    } else {
        fmt.Println("Invalid subscription plan")
    }
}

// func main() {
// 	plan := "premium"

// 	switch plan {
// 	case "basic":
// 			fmt.Println("Maximum 2 members")
// 	case "premium":
// 			fmt.Println("Maximum 5 members")
// 	case "luxury":
// 			fmt.Println("Maximum 15 members")
// 	default:
// 			fmt.Println("Invalid subscription plan")
// 	}
// }