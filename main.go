package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func main() {
	// var r float32 = 4.0
	// luas, keliling := hasil(r)
	// fmt.Printf("Lingkaran dengan jari-jari %.2f: Luasnya %.2f dan Kelilingnya %.2f", r, luas, keliling)

	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("Masukkan input (angka): ")
	for scanner.Scan() {
		input := scanner.Text()
		num, err := strconv.Atoi(input)
		if err != nil {
			fmt.Println(err)
			break
		}
		triangle(num)
		fmt.Print("Masukkan input (angka): ")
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
