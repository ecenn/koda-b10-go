package mini10messages

import "fmt"

type Message struct {
	Name    string
	Content string
}

var messages = []Message{
	{Name: "Mama", Content: "Jangan mandi malem-malem"},
	{Name: "Papa", Content: "Kasih tau kalo gak pulang"},
	{Name: "Nenek", Content: "Tiap hari push rank mulu, sini by one sama nenek"},
	{Name: "Kakak", Content: "P pinjem seratus"},
	{Name: "Saya", Content: "Minggu depan ada ujian Matematika"},
}

func MessageContainer() {
	c := make(chan Message)

	go func() {
		MessageSender(c)
	}()

	for data := range c {
		fmt.Printf("%s - %s\n", data.Content, data.Name)
	}
}

func MessageSender(cin chan<- Message) {
	defer close(cin)
	for _, message := range messages {
		cin <- message
	}
}
