package main

import (
	"fmt"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

// StudentScore 定义学生评论成绩结构体
type StudentScore struct {
	Name  string    `json:"name" binding:"required"`
	Score []float64 `json:"score" binding:"required"`
}

// ScoreResponse 定义返回结果结构体
type ScoreResponse struct {
	Average float64 `json:"average"`
}

func main() {
	r := gin.Default()
	r.Static("/Resource", "./Resource")
	r.GET("/talk", getTalkInfo)
	r.GET("/cat", getPicture)
	r.POST("/getAvg", getScoreAvg)
	err := r.Run(":8080")
	if err != nil {
		fmt.Println("启动服务失败")
	}
}

func getScoreAvg(c *gin.Context) {
	var studentScore StudentScore
	if err := c.ShouldBindJSON(&studentScore); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": http.StatusBadRequest,
			"msg":  "参数错误: " + err.Error(),
			"data": "",
		})
		return
	}
	var sum float64
	for _, v := range studentScore.Score {
		sum += v
	}
	avg := sum / float64(len(studentScore.Score))
	c.JSON(http.StatusOK, gin.H{
		"code": http.StatusOK,
		"msg":  "成功",
		"data": ScoreResponse{
			Average: avg,
		},
	})
}

func getTalkInfo(c *gin.Context) {
	msg := c.Query("msg")
	if msg == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": http.StatusBadRequest,
			"msg":  "参数错误",
			"data": "",
		})
	} else {
		if msg == "ping" {
			c.JSON(http.StatusOK, gin.H{
				"code": http.StatusOK,
				"msg":  "成功",
				"data": "ping",
			})
		} else if msg == "helloserver" {
			c.JSON(http.StatusOK, gin.H{
				"code": http.StatusOK,
				"msg":  "成功",
				"data": "helloclient",
			})
		} else {
			c.JSON(http.StatusBadRequest, gin.H{
				"code": http.StatusBadRequest,
				"msg":  "参数错误",
				"data": "",
			})
		}
	}
}

func getPicture(c *gin.Context) {
	path := "./Resource/cat.jpg"
	if _, err := os.Stat(path); os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{
			"code": http.StatusNotFound,
			"msg":  "图片不存在",
			"data": "",
		})
	} else {
		c.File(path)
	}
}
