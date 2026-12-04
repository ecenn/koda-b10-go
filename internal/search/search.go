package search

import "fmt"

func SearchPerson(users []string, name string) {
	var filtered = []string{}
	for _, u := range users {
		if u == name {
			filtered = append(filtered, u)
		}
	}
	fmt.Println(filtered)
}
