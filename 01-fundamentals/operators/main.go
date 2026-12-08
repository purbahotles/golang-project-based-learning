package main

import "fmt"

func main() {

		fmt.Println("\n=== Operators in Go ===")
    a := 10
    b := 3

    fmt.Println("Addition:", a+b)
    fmt.Println("Subtraction:", a-b)
    fmt.Println("Multiplication:", a*b)
    fmt.Println("Division:", a/b)
    fmt.Println("Modulus:", a%b)




		fmt.Println("\n=== Comparison Operators ===")
		age := 28

    fmt.Println(age == 28)
    fmt.Println(age != 25)
    fmt.Println(age > 18)
    fmt.Println(age < 30)
    fmt.Println(age >= 28)
    fmt.Println(age <= 20)


		fmt.Println("\n=== Logical Operators ===")

		isDeveloper := true

    fmt.Println(age >= 18 && isDeveloper)
    fmt.Println(age < 18 || isDeveloper)
    fmt.Println(!isDeveloper)



		fmt.Println("\n=== Assignment Operators ===")
		balance := 100

    balance += 50
    fmt.Println(balance)

    balance -= 30
    fmt.Println(balance)

    balance *= 2
    fmt.Println(balance)

		

    fmt.Println("\n=== EVENT BUDGET CALCULATOR ===")

		venueBudget := 5000000
    cateringBudget := 8000000
    decorationBudget := 3000000
    documentationBudget := 2000000
    availableBudget := 25000000

    totalExpense := venueBudget + cateringBudget + decorationBudget + documentationBudget

    remainingBudget := availableBudget - totalExpense

    budgetSufficient := availableBudget >= totalExpense

    budgetHealthy := remainingBudget > 0 && budgetSufficient

    documentationBudget += 500000

    fmt.Println("Total Expense:", totalExpense)
    fmt.Println("Remaining Budget:", remainingBudget)
    fmt.Println("Budget Sufficient:", budgetSufficient)
    fmt.Println("Budget Healthy:", budgetHealthy)
    fmt.Println("Updated Documentation Budget:", documentationBudget)

		// nl -ba 01-fundamentals/operators/main.go | sed -n '70,82p' ===> check line error

}