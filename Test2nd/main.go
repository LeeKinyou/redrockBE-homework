package main

import (
	"Test2nd/ProductSystem"
	"Test2nd/ThreadTest"
	"fmt"
	"sync"
)

func task1() {
	// 4. 在 main 函数中:
	//   - 创建一个商品: "Go编程书", 89.5元, 库存10本
	//   - 尝试售卖5本
	//   - 进货20本
	//   - 尝试售卖30本(应该失败)
	//   - 打印商品信息和库存总价值
	product := ProductSystem.Product{
		Name:  "Go编程书",
		Price: 89.5,
		Stock: 10,
	}
	success, message := product.Sell(5)
	fmt.Println("售卖5本:", "是否成功：", success, " ", message, ", 剩余库存:", product.Stock)
	product.Restock(20)
	fmt.Println("进货20本, 当前库存:", product.Stock)
	success, message = product.Sell(30)
	fmt.Println("售卖30本:", "是否成功：", success, " ", message, ", 剩余库存:", product.Stock)
	fmt.Println(product.Info())
}
func task2() {
	files := []string{"file1.zip", "file2.pdf", "file3.mp4"}
	fmt.Println("开始下载文件...")
	results := make(chan string, len(files))
	var wg sync.WaitGroup
	for _, file := range files {
		wg.Add(1)
		go ThreadTest.Download(file, &wg, results)
	}
	go func() {
		wg.Wait()
		close(results)
	}()

	for result := range results {
		fmt.Println(result)
	}
	fmt.Println("所有文件下载完成!")
}

func task3() {
	var counter ThreadTest.Counter
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(num int) {
			for j := 1; j <= 10; j++ {
				counter.Increment(num, j)
			}
			wg.Done()
		}(i)
	}
	wg.Wait()
	fmt.Println("最终计数:", counter.Value())
}
func main() {
	task1()
	//task2()
	//task3()
}
