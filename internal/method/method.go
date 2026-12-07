package method

import (
	"fmt"
)

// type Movie struct {
// 	Title    string
// 	Genre    []string
// 	Duration int
// }

// func NewMovie(title string, genre []string, duration int) *Movie {
// 	return &Movie{
// 		Title:    title,
// 		Genre:    genre,
// 		Duration: duration,
// 	}
// }

// func (m *Movie) ShowMovie() {
// 	genres := strings.Join(m.Genre, ", ")
// 	fmt.Printf("Judul: %s\nGenre: %s\nDurasi: %d Menit\n", m.Title, genres, m.Duration)
// }

// func (m *Movie) UpdateDuration(newDuration int) {
// 	m.Duration = newDuration
// }

type Person struct {
	Name    string
	Address string
	Phone   int
}

// constructor
func NewPerson(name, address string, phone int) *Person {
	return &Person{
		Name:    name,
		Address: address,
		Phone:   phone,
	}
}

func (p *Person) print() {
	fmt.Printf("Nama: %s\nAlamat: %s\nNo. HP: %d\n", p.Name, p.Address, p.Phone)
}

func (p *Person) Greet() {
	p.print()
	fmt.Printf("Hai %s! Apa kabar?\n", p.Name)
}

// method setter
func (p *Person) ChangeName(newName string) {
	p.Name = newName
}
