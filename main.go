package main

import (
	"fmt"
)

func main() {
	var r, luas, keliling = hasil(4.0)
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

func hasil(r float32) (outR, outL, outK float32) {
	outR = r
	outL = luas(r)
	outK = keliling(r)
	return outR, outL, outK
}
