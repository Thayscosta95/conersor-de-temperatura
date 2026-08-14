package main

import "fmt"

const ebulicaoF float64 = 212.0

func main() {

	var tempF = ebulicaoF
	var tempC = (tempF - 32) * 5 / 9

	fmt.Println("a temperatura de ebulição da água em °F", tempF)
	fmt.Println("a temperatura de ebulição da água em °C", tempC)

}
