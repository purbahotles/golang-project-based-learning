package main

import (
	"errors"
	"fmt"
	"strconv"
)

func main() {
	input := "" // Contoh input dari pengguna
	count, err := parseTicketCount(input)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Jumlah tiket yang valid:", count)
}

func parseTicketCount(input string) (int, error) {
	count, err := strconv.Atoi(input)
	if err != nil {
		return 0, fmt.Errorf("jumlah tiket harus berupa angka: %w", err)
	}

	if count < 1 {
		return 0, errors.New("jumlah tiket harus minimal 1")
	}

	return count, nil
}
