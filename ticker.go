package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

type PriceLog struct {
	gorm.Model
	Price     float64 `json:"price"`
	Timestamp string  `json:"timestamp"`
}

type CoincheckTicker struct {
	Last float64 `json:"last"`
}

var db *gorm.DB

func initDB() {
	var err error
	db, err = gorm.Open(sqlite.Open("prices.db"), &gorm.Config{})
	if err != nil {
		panic("failed to connect dataBase")
	}
	db.AutoMigrate(&PriceLog{})
}

func fetchPrice() (float64, error) {
	url := "https://coincheck.com/api/ticker"
	resp, err := http.Get(url)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	var ticker CoincheckTicker
	if err := json.NewDecoder(resp.Body).Decode(&ticker); err != nil {
		return 0, err
	}
	return ticker.Last, nil
}

func historyHandler(c *gin.Context) {
	var logs []PriceLog

	result := db.Order("created_at desc").Limit(10).Find(&logs)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "data get error"})
		return
	}

	c.JSON(http.StatusOK, logs)
}

func monitorTask() {
	for {
		price, err := fetchPrice()
		if err != nil {
			fmt.Println("取得エラー:", err)
		} else {
			now := time.Now().Format("2006-01-02 15:04:05")
			newLog := PriceLog{Price: price, Timestamp: now}
			db.Create(&newLog)
		}
		time.Sleep(10 * time.Second)
	}
}

func main() {
	initDB()
	go monitorTask()

	r := gin.Default()
	r.Use(cors.Default())
	r.GET("/history", historyHandler)

	fmt.Println("サーバー起動！ http://localhost:8080/history")
	r.Run(":8080")
}
