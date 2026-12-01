package main
import "fmt"

type balok struct {
	p int
	l int
	t int
	volume int
	luas int
}

func hitungLuas (b balok) int {
	return 2 * (b.p * b.l + b.p * b.t + b.l * b.t)
}

func hitungVolume (b balok) int {
	return b.p * b.l * b.t
}

func main(){
	var b balok 
	fmt.Print("Masukkan panjang balok: ")
	fmt.Scan(&b.p)
	fmt.Print("Masukkan lebar balok: ")
	fmt.Scan(&b.l)
	fmt.Print("Masukkan tinggi balok: ")
	fmt.Scan(&b.t)
	fmt.Print("Luas balok adalah ", hitungLuas(b))
	fmt.Print("Volume balok adalah ", hitungVolume(b))
}