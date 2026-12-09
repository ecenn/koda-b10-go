package main

import checkout "github.com/ecenn/koda-b10-go/internal/mini8_checkout"

func main() {
	// 	users := []string{"John", "Jason", "Jane"}

	// 	scanner := bufio.NewScanner(os.Stdin)
	// 	fmt.Println("\n-- MINI PROGRAM (GO) --")
	// 	fmt.Println("\nPilih program:")
	// 	fmt.Println("1. Luas & Keliling Lingkaran")
	// 	fmt.Println("2. Segitiga")
	// 	fmt.Println("3. Sisip Angka Setelah 66")
	// 	fmt.Println("4. Print Biodata")
	// 	fmt.Println("5. Cari Orang")
	// 	fmt.Println("0. Keluar")
	// 	fmt.Print("Masukkan input (1/2/3/4/5/0): ")

	// Program:
	// 	for scanner.Scan() {
	// 		switch scanner.Text() {
	// 		case "0":
	// 			fmt.Println("\n-- Sampai Jumpa Lagi --")
	// 			break Program
	// 		case "1":
	// 			fmt.Println("\n-- PROGRAM: LUAS & KELILING LINGKARAN --")
	// 			fmt.Print("Masukkan jari-jari lingkaran (angka): ")
	// 		LabelCircle:
	// 			for scanner.Scan() {
	// 				input := scanner.Text()
	// 				c, err := strconv.ParseFloat(input, 64)
	// 				if err != nil || c == 0 {
	// 					fmt.Println("INVALID INPUT: Input bukan angka atau bernilai 0.")
	// 					break LabelCircle
	// 				}
	// 				area, circumference := circle.Circle(c)
	// 				fmt.Printf("Luas: %.2f\n", area)
	// 				fmt.Printf("Keliling: %.2f\n", circumference)
	// 				break LabelCircle
	// 			}
	// 		case "2":
	// 			fmt.Println("\n-- PROGRAM: SEGITIGA --")
	// 			fmt.Print("Masukkan input (angka): ")
	// 		LabelTriangle:
	// 			for scanner.Scan() {
	// 				input := scanner.Text()
	// 				t, err := strconv.Atoi(input)
	// 				if err != nil {
	// 					fmt.Println(err)
	// 					break LabelTriangle
	// 				}
	// 				triangle.Triangle(t)
	// 				break LabelTriangle
	// 			}
	// 		case "3":
	// 			fmt.Println("\n-- PROGRAM: SISIPKAN ANGKA SETELAH 66 --")
	// 			fmt.Print("Masukkan input (angka): ")
	// 		LabelInsert:
	// 			for scanner.Scan() {
	// 				input := scanner.Text()
	// 				n, err := strconv.Atoi(input)
	// 				if err != nil {
	// 					fmt.Println(`\n{n}`)
	// 					break LabelInsert
	// 				}
	// 				insert.InsertNum(n)
	// 				break LabelInsert
	// 			}
	// 		case "4":
	// 			fmt.Println("\n-- PROGRAM: PRINT BIODATA --")
	// 			bio.Bio()
	// 		case "5":
	// 			fmt.Println("\n-- PROGRAM: CARI ORANG --")
	// 			fmt.Print("Masukkan nama: ")
	// 		LabelSearch:
	// 			for scanner.Scan() {
	// 				input := scanner.Text()
	// 				search.SearchPerson(users, input)
	// 				break LabelSearch
	// 			}
	// 		default:
	// 			fmt.Println("INVALID INPUT: Input diluar pilihan yang diberikan.")
	// 		}
	// 		fmt.Println("\n-- MINI PROGRAM (GO) --")
	// 		fmt.Println("\nPilih program:")
	// 		fmt.Println("1. Luas & Keliling Lingkaran")
	// 		fmt.Println("2. Segitiga")
	// 		fmt.Println("3. Sisip Angka Setelah 66")
	// 		fmt.Println("4. Print Biodata")
	// 		fmt.Println("5. Cari Orang")
	// 		fmt.Println("0. Keluar")
	// 		fmt.Print("Masukkan input (1/2/3/4/5/0): ")
	// 	}

	// MINITASK 6
	// test_valid := orf.Extract("test.txt")
	// fmt.Print(test_valid)

	// test_error :=
	// fmt.Print(test_error)
	// orf.Extract("test.jpg")

	// test_panic :=
	// fmt.Print(test_panic)
	// orf.Extract("internal")

	// EXAMPLE METHOD
	// agakLaen := method.NewMovie("Agak Laen", []string{"Parodi", "Dagelan", "Komedi", "Horror"}, 119)
	// agakLaen.ShowMovie()
	// agakLaen.UpdateDuration(120)
	// agakLaen.ShowMovie()

	// MINITASK 7
	// jason := method.NewPerson("Jason", "Depok", 81280809090)
	// jason.Greet()
	// jason.ChangeName("Felix")
	// jason.Greet()

	// MINITASK 8
	var bca = checkout.BankPayment{Name: "BCA"}
	var gopay = checkout.OnlinePayment{Name: "Gopay"}
	var prices = []int{100000, 75000, 50000}
	var fake = []int{0, 0, 0}

	checkout.Checkout(bca, prices)
	checkout.Checkout(bca, fake)
	checkout.Checkout(gopay, prices)
	checkout.Checkout(gopay, fake)

	// MINITASK 9
	// routine.MorningRoutines()

	// MINITASK 10
	// messages.MessageContainer()

}
