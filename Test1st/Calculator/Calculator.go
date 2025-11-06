package Calculator

import (
	"errors"
	"fmt"
)

type Calculator struct {
	a   int
	b   int
	opt string
}

func New(a int, b int, opt string) *Calculator {
	return &Calculator{a, b, opt}
}

func (cal *Calculator) Calculate() (int, error) {
	switch cal.opt {
	case "+":
		return cal.a + cal.b, nil
	case "-":
		return cal.a - cal.b, nil
	case "*":
		return cal.a * cal.b, nil
	case "/":
		return cal.a / cal.b, nil
	default:
		return -1, errors.New("非法操作符")
	}
}

func MainPrintWindow() {
	var a, b int
	var opt string
	for {
		fmt.Println("欢迎使用Go语言计算器!\n请输入两个整数和一个操作符，进行四则运算\n输入exit退出程序")
		fmt.Print("请输入第一个整数:")
		_, err := fmt.Scanf("%d", &a)
		if err != nil {
			fmt.Println(err)
			continue
		}
		fmt.Print("请输入操作符:")
		_, err = fmt.Scanf("%s", &opt)
		if err != nil {
			fmt.Println(err)
			continue
		}
		fmt.Print("请输入第二个整数:")
		_, err = fmt.Scanf("%d", &b)
		if err != nil {
			fmt.Println(err)
			continue
		}
		cal := New(a, b, opt)
		result, err := cal.Calculate()
		if err != nil {
			fmt.Println(err)
			continue
		}
		fmt.Println(a, opt, b, "=", result)
		fmt.Print("是否继续?(Y/N):")
		_, err = fmt.Scanf("%s", &opt)
		if opt == "Y" {
			break
		}
	}
}
