package ThreadTest

import (
	"fmt"
	"sync"
	"time"
)

// Download
//
//	func download(filename string, wg *sync.WaitGroup, results chan<- string)
//	- 使用 defer wg.Done()
//	- 模拟下载: time.Sleep(time.Second)
//	- 发送结果到 channel: "文件名 下载完成"
func Download(filename string, wg *sync.WaitGroup, results chan<- string) {
	defer wg.Done()
	fmt.Println("开始下载:", filename)
	time.Sleep(time.Second)
	results <- fmt.Sprintf("%s 下载完成", filename)
	fmt.Println("下载完成:", filename)
}
