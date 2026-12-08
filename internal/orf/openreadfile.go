package orf

import (
	"fmt"
	"io"
	"os"
)

func Extract(x string) (y string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("recover panic: %s\n", r)
		}
	}()

	file, err := os.Open(x)
	if err != nil {
		fmt.Println("error open file:", err)
		return
	}
	defer file.Close()

	text, err := io.ReadAll(file)
	if err != nil {
		panic("panic: error read file")
	}

	return string(text)
}
