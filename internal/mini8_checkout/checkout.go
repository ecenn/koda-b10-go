package checkout

import (
	"errors"
	"fmt"
)

type IPayment interface {
	Checkout([]int)
}

func Checkout(p IPayment, total []int) {
	p.Checkout(total)
}

type BankPayment struct {
	Name string
}

func (b BankPayment) Checkout(list []int) {
	total, err := totalPrice(list)

	if len(list) == 0 || total == 0 {
		fmt.Println("Error:", err)
		return
	}

	fmt.Printf("Tagihan %d berhasil dibayar via %s (Bank)\n", total, b.Name)
}

type OnlinePayment struct {
	Name string
}

func (o OnlinePayment) Checkout(list []int) {
	total, err := totalPrice(list)
	if len(list) == 0 || total == 0 {
		fmt.Println("Error:", err)
		return
	}
	fmt.Printf("Tagihan %d berhasil dibayar via %s (Online)\n", total, o.Name)
}

// utils
func totalPrice(list []int) (int, error) {
	var total int = 0
	for _, price := range list {
		total += price
	}
	if total == 0 {
		err := errors.New("Tagihan berjumlah 0")
		return total, err
	}
	return total, nil
}
