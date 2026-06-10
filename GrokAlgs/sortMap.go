package main

import (
	"fmt"
	"sort"
)

type contact struct {
	name   string
	number string
}

func main() {
	phoneBook := map[string]string{
		"Grace":   "+7890123456",
		"Liam":    "+8765432109",
		"Alice":   "+1234567890",
		"Noah":    "+6543210987",
		"Ivy":     "+9012345678",
		"Frank":   "+6789012345",
		"Charlie": "+3456789012",
		"Olivia":  "+5432109876",
		"Jack":    "+0123456789",
		"Eve":     "+5678901234",
		"David":   "+4567890123",
		"Hank":    "+8901234567",
		"Mia":     "+7654321098",
		"Bob":     "+2345678901",
		"Kate":    "+9876543210",
	}
	sortPhoneBook := sso(phoneBook)

	for _, i := range sortPhoneBook {
		fmt.Printf("Name: %s | Number: %s\n", i.name, i.number)
	}

}

func sso(book map[string]string) (res []contact) {
	sl := []string{}
	for i := range book {
		sl = append(sl, i)
	}
	sort.Strings(sl)
	for _, i := range sl {
		res = append(
			res, contact{name: i, number: book[i]})
	}
	return res
}
