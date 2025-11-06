package main

import (
	"Test1st/Calculator"
	"Test1st/MultiplicationTable"
	"Test1st/RomanToInt"
	"fmt"
)

func lv1() {
	MultiplicationTable.PrintTable(9)
}

func lv2() {
	Calculator.MainPrintWindow()
}

func lv3(s string) {
	fmt.Println(RomanToInt.RomanToInt(s))
}

func lv4() {
	Calculator.MainPrintWindowPro()
}
func main() {
	lv1()
	//lv2()
	//lv3("MCMXCIV")
	//lv4()
}
