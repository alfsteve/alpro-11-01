package main

import (
	"fmt"
	"math"
)

type titik struct {
	x, y float64
}

func akar(x float64) float64 {
	return math.Sqrt(x)
}

func jarak(P1, P2 titik) float64 {
	selisihX := P1.x - P2.x
	selisihY := P1.y - P2.y

	hasil := (selisihX * selisihX) + (selisihY * selisihY)

	return akar(hasil)
}

func main() {
	var P1, P2 titik

	fmt.Scan(&P1.x, &P1.y)
	fmt.Scan(&P2.x, &P2.y)

	fmt.Println(jarak(P1, P2))
}