package bio

import "fmt"

type bio struct {
	name      string
	photo     string
	email     string
	age       int
	phone     int
	isMarried bool
	education edu
}

type edu struct {
	school string
	major  string
}

func Bio() {
	edu1 := edu{
		school: "universitas",
		major:  "engineering",
	}

	person1 := bio{
		name:      "jason",
		photo:     "jason.jpg",
		email:     "jason@mail.com",
		age:       20,
		phone:     81280809090,
		isMarried: false,
		education: edu1,
	}

	edu2 := edu{
		school: "universitas",
		major:  "pertanian",
	}

	person2 := bio{
		name:      "felix",
		photo:     "felix.jpg",
		email:     "felix@mail.com",
		age:       28,
		phone:     81290908080,
		isMarried: true,
		education: edu2,
	}

	fmt.Println(person1)
	fmt.Println(person2)
}
