package main

import (
	"fmt"
)

func main() {
	var r float32 = 4.0
	var luas, keliling = hasil(r)
	fmt.Printf("Lingkaran dengan jari-jari %.2f: Luasnya %.2f dan Kelilingnya %.2f", r, luas, keliling)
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
