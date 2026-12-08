package main

import "fmt"

var names = []string{"Budi", "Ani", "Citra"}
var numbers = []int{10, 20, 30}

func main() {
	participants := []string{"Budi", "Ani", "Citra"}
	fmt.Println("Peserta awal:", participants)

	participants = append(participants, "Deni")
	fmt.Println("Peserta setelah ditambah:", participants)

	participants = removeParticipant(participants, 1)
	fmt.Println("Peserta setelah Ani dihapus:", participants)
	fmt.Println("Jumlah peserta:", len(participants))

	names = removeElement(names, 1)
	numbers = removeElement(numbers, 0)

	fmt.Println("Names setelah dihapus:", names)
	fmt.Println("Numbers setelah dihapus:", numbers)
}

func removeParticipant(participants []string, index int) []string {
	if index < 0 || index >= len(participants) {
		return participants
	}

	return append(participants[:index], participants[index+1:]...)
}

func removeElement[T any](items []T, index int) []T {
	if index < 0 || index >= len(items) {
		return items
	}

	return append(items[:index], items[index+1:]...)
}
