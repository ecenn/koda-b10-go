package routine

import (
	"fmt"
	"sync"
	"time"
)

func MorningRoutines() {
	var wg sync.WaitGroup

	wg.Go(DoomScrolling)
	wg.Go(Jogging)
	wg.Go(Shower)
	wg.Go(Breakfast)
	wg.Go(Tidy)
	wg.Wait()

	fmt.Println("Berangkat kerja! (sambil scrolling :v)")
}

func DoomScrolling() {
	fmt.Println("Mulai doom scrolling...")
	time.Sleep(1000 * time.Millisecond)
	fmt.Println("Masih doom scrolling")
}

func Jogging() {
	fmt.Println("Mulai jogging...")
	time.Sleep(99 * time.Millisecond)
	fmt.Println("Selesai jogging")
}

func Shower() {
	time.Sleep(100 * time.Millisecond)
	fmt.Println("Mulai mandi...")
	time.Sleep(100 * time.Millisecond)
	fmt.Println("Selesai mandi")
}

func Breakfast() {
	time.Sleep(100 * time.Millisecond)
	fmt.Println("Mulai sarapan...")
	time.Sleep(100 * time.Millisecond)
	fmt.Println("Selesai sarapan")
}

func Tidy() {
	time.Sleep(250 * time.Millisecond)
	fmt.Println("Mulai merapikan tempat tidur...")
	time.Sleep(100 * time.Millisecond)
	fmt.Println("Selesai merapikan tempat tidur")
}
