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

	fmt.Println(person1)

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

	fmt.Println(person2)

	// var r float32 = 4.0
	// luas, keliling := hasil(r)
	// fmt.Printf("Lingkaran dengan jari-jari %.2f: Luasnya %.2f dan Kelilingnya %.2f", r, luas, keliling)

	// scanner := bufio.NewScanner(os.Stdin)
	// fmt.Println("Pilih program:")
	// fmt.Println("1. Luas & Keliling Lingkaran")
	// fmt.Println("2. Segitiga")
	// fmt.Println("0. Keluar")
	// fmt.Println("Masukkan input (1/2/0): ")
	// for scanner.Scan() {
	// 	program := scanner.Text()
	// 	switch program {
	// 	case "0":
	// 		fmt.Println("Program: Luas & Keliling Lingkaran")
	// 	case "1":
	// 		fmt.Println("PROGRAM: SEGITIGA")
	// 		fmt.Print("Masukkan input (angka): ")
	// 		for scanner.Scan() {
	// 			input := scanner.Text()
	// 			num, err := strconv.Atoi(input)
	// 			if err != nil {
	// 				fmt.Println(err)
	// 				break
	// 			}
	// 			triangle(num)
	// 		}
	// 	case "2":
	// 		fmt.Print("")
	// 	default:
	// 		fmt.Println("INVALID INPUT: Input diluar pilihan yang diberikan.")
	// 	}
	// 	fmt.Println("Pilih program:")
	// 	fmt.Println("1. Luas & Keliling Lingkaran")
	// 	fmt.Println("2. Segitiga")
	// 	fmt.Println("0. Keluar")
	// 	fmt.Println("Masukkan input (0/1): ")
	// }
}

func insertNum() {
	scores := []int{50, 75, 66, 20, 32, 90}
	idx := slices.Index(scores, 66)
	before66 := scores[:idx+1]
	ans := make([]int, len(before66))
	copy(ans, before66)
	ans = append(ans, 88)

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

func hasil(r float32) (outL, outK float32) {
	outL = luas(r)
	outK = keliling(r)
	return outL, outK
}

func triangle(i int) {
	if i < 3 {
		fmt.Println("Error: input harus lebih dari 3")
	} else {
		for x := i; x > 0; x-- {
			for y := x; y > 0; y-- {
				fmt.Print("* ")
			}
			fmt.Println("")
		}
	}
}
