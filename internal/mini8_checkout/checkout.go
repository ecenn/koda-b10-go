package checkout

import (
	"errors"
	"fmt"
)

type Payment interface {
	Checkout()
	FakePay()
}

type BankPayment struct {
	Name string
}

type OnlinePayment struct {
	Name string
}

func (b *BankPayment) Checkout(list []int) {
	total, _ := totalPrice(list)
	fmt.Printf("Tagihan %d berhasil dibayar via %s (Bank)\n", total, b.Name)
}

func (o *OnlinePayment) Checkout(list []int) {
	total, _ := totalPrice(list)
	fmt.Printf("Tagihan %d berhasil dibayar via %s (Online)\n", total, o.Name)
}

func totalPrice(list []int) (int, error) {
	var total int = 0
	for _, price := range list {
		total += price
	}
	if total == 0 {
		err := errors.New("tagihan berjumlah 0")
		return total, err
	}
	return total, nil
}

func (b *BankPayment) FakePay(list []int) {
	total, err := totalPrice(list)

	if len(list) == 0 || total == 0 {
		fmt.Println("Pembayaran gagal! List total pembayaran:", list)
		fmt.Println("Error:", err)
		return
	}
	fmt.Printf("Tagihan %d berhasil dibayar via %s (Bank)\n", total, b.Name)
	fmt.Print(total)
}

func (o *OnlinePayment) FakePay(list []int) {
	total, err := totalPrice(list)

	if len(list) == 0 || total == 0 {
		fmt.Println("Pembayaran gagal! List total pembayaran:", list)
		fmt.Println("Error:", err)
		return
	}

	fmt.Printf("Tagihan %d berhasil dibayar via %s (Online)\n", total, o.Name)
	fmt.Print(total)
}
