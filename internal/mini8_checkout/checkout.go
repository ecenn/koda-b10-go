package checkout

type Payment interface {
	Checkout()
}

type BankPayment struct{
	Name string
}

bca := BankPayment{Name: "Bank Central Asia"}

func (b *BankPayment) Checkout() {}

type OnlinePayment struct{
	Name string
}

gopay := OnlinePayment{Name: "Gopay"}

func (o *OnlinePayment) Checkout() {}

var PriceList = []int{}
