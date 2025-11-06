package Calculator

import (
	"fmt"
	"strconv"
)

type CalculatorPro struct {
	formula string
	opt     string
}

func NewCalculatorPro(formula string) *CalculatorPro {
	return &CalculatorPro{
		formula: formula,
	}
}
func (cal *CalculatorPro) Calculate() (float64, error) {
	return cal.evaluate(cal.formula)
}

func isDigit(b byte) bool {
	return b >= '0' && b <= '9'
}

func isOperator(b byte) bool {
	return b == '+' || b == '-' || b == '*' || b == '/'
}

func getPrecedence(op string) int {
	switch op {
	case "+", "-":
		return 1
	case "*", "/":
		return 2
	default:
		return 0
	}
}

func (cal *CalculatorPro) calculate(a, b float64, op string) (float64, error) {
	switch op {
	case "+":
		return a + b, nil
	case "-":
		return a - b, nil
	case "*":
		return a * b, nil
	case "/":
		if b == 0 {
			return 0, fmt.Errorf("除数不能为0")
		}
		return a / b, nil
	default:
		return -1, fmt.Errorf("不支持的操作符: %s", op)
	}
}

func (cal *CalculatorPro) evaluate(expr string) (float64, error) {
	numbers := NewStack[float64]()
	operators := NewStack[string]()

	i := 0
	for i < len(expr) {
		if isDigit(expr[i]) || expr[i] == '.' {
			start := i
			for i < len(expr) && (isDigit(expr[i]) || expr[i] == '.') {
				i++
			}
			num, err := strconv.ParseFloat(expr[start:i], 64)
			if err != nil {
				return -1, fmt.Errorf("无效数字: %s", expr[start:i])
			}
			numbers.Push(num)
		} else if expr[i] == '(' {
			operators.Push("(")
			i++
		} else if expr[i] == ')' {
			for !operators.IsEmpty() {
				op, _ := operators.Top()
				if op == "(" {
					break
				}
				if numbers.Size() < 2 {
					return -1, fmt.Errorf("表达式格式错误")
				}
				b, _ := numbers.Pop()
				a, _ := numbers.Pop()
				operator, _ := operators.Pop()

				result, err := cal.calculate(a, b, operator)
				if err != nil {
					return -1, err
				}
				numbers.Push(result)
			}
			if !operators.IsEmpty() {
				_, err := operators.Pop()
				if err != nil {
					return -1, err
				}
			}
			i++
		} else if isOperator(expr[i]) {
			for !operators.IsEmpty() {
				op, err := operators.Top()
				if err != nil || op == "(" ||
					getPrecedence(op) < getPrecedence(string(expr[i])) {
					break
				}
				if numbers.Size() < 2 {
					return -1, fmt.Errorf("表达式格式错误")
				}
				b, _ := numbers.Pop()
				a, _ := numbers.Pop()
				operator, _ := operators.Pop()

				result, err := cal.calculate(a, b, operator)
				if err != nil {
					return -1, err
				}
				numbers.Push(result)
			}
			operators.Push(string(expr[i]))
			i++
		} else {
			return -1, fmt.Errorf("不支持的字符: %c", expr[i])
		}
	}

	for !operators.IsEmpty() {
		op, _ := operators.Top()
		if op == "(" || op == ")" {
			return -1, fmt.Errorf("括号不匹配")
		}
		if numbers.Size() < 2 {
			return -1, fmt.Errorf("表达式格式错误")
		}
		b, _ := numbers.Pop()
		a, _ := numbers.Pop()
		operator, _ := operators.Pop()

		result, err := cal.calculate(a, b, operator)
		if err != nil {
			return -1, err
		}
		numbers.Push(result)
	}

	if numbers.Size() != 1 {
		return -1, fmt.Errorf("表达式格式错误")
	}

	result, _ := numbers.Pop()
	return result, nil
}

func MainPrintWindowPro() {
	var formula string
	for {
		fmt.Print("欢迎使用Go语言计算器!\n请输入一个合法的算术表达式，例如:(3.14+2.71)*2/5\n输入exit退出程序\n请输入:")
		_, err := fmt.Scanf("%s", &formula)
		if err != nil {
			fmt.Println(err)
			continue
		}
		if formula == "exit" {
			break
		}
		result, err := NewCalculatorPro(formula).Calculate()
		if err != nil {
			fmt.Println(err)
			continue
		}
		fmt.Printf("结果是: %.6f\n", result)
		fmt.Println("-----------------------------")
	}
}
