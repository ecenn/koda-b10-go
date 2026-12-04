package main

import (
	"fmt"
	"slices"
)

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

func main() {
	// edu1 := edu{
	// 	school: "universitas",
	// 	major:  "engineering",
	// }

	// person1 := bio{
	// 	name:      "jason",
	// 	photo:     "jason.jpg",
	// 	email:     "jason@mail.com",
	// 	age:       20,
	// 	phone:     81280809090,
	// 	isMarried: false,
	// 	education: edu1,
	// }

	// fmt.Println(person1)

	// edu2 := edu{
	// 	school: "universitas",
	// 	major:  "pertanian",
	// }

	// person2 := bio{
	// 	name:      "felix",
	// 	photo:     "felix.jpg",
	// 	email:     "felix@mail.com",
	// 	age:       28,
	// 	phone:     81290908080,
	// 	isMarried: true,
	// 	education: edu2,
	// }

	// fmt.Println(person2)

	// 	scanner := bufio.NewScanner(os.Stdin)
	// 	fmt.Println("\n-- MINI PROGRAM (GO) --")
	// 	fmt.Println("\nPilih program:")
	// 	fmt.Println("1. Luas & Keliling Lingkaran")
	// 	fmt.Println("2. Segitiga")
	// 	fmt.Println("3. Sisip Angka Setelah 66")
	// 	fmt.Println("4. Biodata")
	// 	fmt.Println("0. Keluar")
	// 	fmt.Print("Masukkan input (1/2/3/4/0): ")

	// Program:
	// 	for scanner.Scan() {
	// 		switch scanner.Text() {
	// 		case "0":
	// 			fmt.Println("\n-- Sampai Jumpa Lagi --")
	// 			break Program
	// 		// case "1":
	// 		// 	fmt.Println("\n-- PROGRAM: LUAS & KELILING LINKARAN --")
	// 		// 	fmt.Print("Masukkan jari-jari lingkaran (angka): ")
	// 		// Circle:
	// 		// 	for scanner.Scan() {
	// 		// 		input := scanner.Text()
	// 		// 		c, err := strconv.ParseFloat(input, 64)
	// 		// 		if err != nil || c == 0 {
	// 		// 			fmt.Println("INVALID INPUT: Input bukan angka atau bernilai 0.")
	// 		// 			break Circle
	// 		// 		}
	// 		// 		lingkaran(c)
	// 		// 		break Circle
	// 		// 	}
	// 		case "2":
	// 			fmt.Println("\n-- PROGRAM: SEGITIGA --")
	// 			fmt.Print("Masukkan input (angka): ")
	// 		Triangle:
	// 			for scanner.Scan() {
	// 				input := scanner.Text()
	// 				t, err := strconv.Atoi(input)
	// 				if err != nil {
	// 					fmt.Println(err)
	// 					break Triangle
	// 				}
	// 				segitiga(t)
	// 				break Triangle
	// 			}
	// 		case "3":
	// 			fmt.Println("\n-- PROGRAM: SISIPKAN ANGKA SETELAH 66 --")
	// 			fmt.Print("Masukkan input (angka): ")
	// 		Insert:
	// 			for scanner.Scan() {
	// 				input := scanner.Text()
	// 				n, err := strconv.Atoi(input)
	// 				if err != nil {
	// 					fmt.Println(`\n{n}`)
	// 					break Insert
	// 				}
	// 				sisipAngka(n)
	// 				break Insert
	// 			}
	// 		// case "4":
	// 		// 	fmt.Println("\n-- PROGRAM: BIODATA --")
	// 		// Biodata:
	// 		// 	for scanner.Scan() {
	// 		// 		input := scanner.Text()
	// 		// 		n, err := strconv.Atoi(input)
	// 		// 		if err != nil {
	// 		// 			fmt.Println(n)
	// 		// 			break Biodata
	// 		// 		}
	// 		// 		sisipAngka()
	// 		// 		break Biodata
	// 		// 	}
	// 		default:
	// 			fmt.Println("INVALID INPUT: Input diluar pilihan yang diberikan.")
	// 		}
	// 		fmt.Println("\n-- MINI PROGRAM (GO) --")
	// 		fmt.Println("\nPilih program:")
	// 		fmt.Println("1. Luas & Keliling Lingkaran")
	// 		fmt.Println("2. Segitiga")
	// 		fmt.Println("3. Sisip Angka Setelah 66")
	// 		fmt.Println("4. Biodata")
	// 		fmt.Println("0. Keluar")
	// 		fmt.Print("Masukkan input (1/2/3/4/0): ")
	// 	}
	users := []string{"John", "Jason", "Jane"}
	searchPerson(users, "John")
}

func searchPerson(users []string, name string) {
	var filtered = []string{}
	for _, u := range users {
		if u == name {
			filtered = append(filtered, u)
		}
	}
	fmt.Println(filtered)
}

func sisipAngka(num int) {
	scores := []int{50, 75, 66, 20, 32, 90}
	idx := slices.Index(scores, 66)
	before66 := scores[:idx+1]
	ans := make([]int, len(before66))
	copy(ans, before66)
	ans = append(ans, num)

	after66 := scores[idx+1:]
	ans = append(ans, after66...)
	fmt.Println(ans)
	for i := 0; i < len(ans); i++ {
		fmt.Println(ans[i])
	}
}

func luas(r float32) (out float32) {
	out = r * r * 3.14
	return out
}

func keliling(r float32) (out float32) {
	out = 2 * r * 3.14
	return out
}

func lingkaran(r float32) (outL, outK float32) {
	outL = luas(r)
	outK = keliling(r)
	return outL, outK
}

func segitiga(i int) {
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
