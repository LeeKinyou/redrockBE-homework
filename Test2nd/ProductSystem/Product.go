package ProductSystem

import "fmt"

// Product 结构体:
type Product struct {
	Name  string
	Price float64
	Stock int // 库存数量
}

// TotalValue float64
// 计算库存总价值(价格 × 数量)
func (p *Product) TotalValue() float64 {
	return p.Price * float64(p.Stock)
}

// IsInStock bool
//
//	判断是否有货(库存 > 0)
func (p *Product) IsInStock() bool {
	return p.Stock > 0
}

// Info string
// 返回格式化信息:"商品: xxx, 单价: ¥xx.x, 库存: xx件"
func (p *Product) Info() string {
	return fmt.Sprintf("商品: %s, 单价: ¥%.1f, 库存: %d件", p.Name, p.Price, p.Stock)
}

// Restock amount int
// 进货(增加库存)
func (p *Product) Restock(amount int) {
	p.Stock += amount
}

// Sell (amount int) (success bool, message string)
//
//	售卖商品,返回是否成功和消息
//	如果库存不足,返回 (false, "库存不足")
//	如果成功,返回 (true, "售卖成功")
func (p *Product) Sell(amount int) (bool, string) {
	if amount > p.Stock {
		return false, "库存不足"
	}
	p.Stock -= amount
	return true, "售卖成功"
}

// 预期输出:
// 售卖5本: 成功, 剩余库存: 5
// 进货20本, 当前库存: 25
// 售卖30本: 失败, 库存不足
//
// 商品信息:
// 商品: Go编程书, 单价: ¥89.5, 库存: 25件
// 库存总价值: ¥2237.50

//GOROOT=D:\language\go #gosetup
//GOPATH= #gosetup
//D:\language\go\bin\go.exe build -o C:\Users\xd141\AppData\Local\JetBrains\GoLand2025.2\tmp\GoLand\___go_build_main_go2nd.exe D:\CodeWorksapce\GoLandWorkspace\Test\2nd\main.go #gosetup
//C:\Users\xd141\AppData\Local\JetBrains\GoLand2025.2\tmp\GoLand\___go_build_main_go2nd.exe #gosetup
//售卖5本: 是否成功： true   售卖成功 , 剩余库存: 5
//进货20本, 当前库存: 25
//售卖30本: 是否成功： false   库存不足 , 剩余库存: 25
//商品: Go编程书, 单价: ¥89.5, 库存: 25件
