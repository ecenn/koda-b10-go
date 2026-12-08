package triangle

import "fmt"

func Triangle(i int) {
	if i < 3 {
		fmt.Println("ERROR: input harus lebih dari 3")
	} else {
		for x := i; x > 0; x-- {
			for y := x; y > 0; y-- {
				fmt.Print("* ")
			}
			fmt.Println("")
		}
	}
}
