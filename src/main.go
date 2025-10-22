package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	convertFile "media-converter/src/convert-file"
	convertVideo "media-converter/src/convert-video"
	queue "media-converter/src/queue"
)

func startAPI() {
	// Tạo một kênh để nhận tín hiệu
	signalChannel := make(chan os.Signal, 1)
	signal.Notify(signalChannel, syscall.SIGTERM, syscall.SIGINT)

	r := gin.Default() // Tạo một instance của Gin

	// Định nghĩa routes từ file routes.go
	convertVideo.SetupRoutes(r)
	convertFile.SetupRoutes(r)

	go func() {
		log.Println("Server running on port " + os.Getenv("APP_PORT"))
		if err := r.Run(":" + os.Getenv("APP_PORT")); err != nil {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Chờ tín hiệu từ hệ thống
	<-signalChannel
}

func main() {
	//Dinh nghia env
	err := godotenv.Load("../.env")
	if err != nil {
		err = godotenv.Load("/app/.env")
		if err != nil {
			fmt.Println(err)
			log.Fatal("Error loading .env file")
		}
	}

	//Tat log debug
	if os.Getenv("LOG_DEBUG") != "1" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Tạo WaitGroup để đồng bộ các goroutine
	var wg sync.WaitGroup

	// Khởi chạy API trong goroutine
	wg.Add(1)
	go func() {
		defer wg.Done()
		startAPI()
	}()

	// Khởi chạy consumer trong goroutine
	wg.Add(1)
	go func() {
		defer wg.Done()
		queue.StartConsumer()
	}()

	// Đợi các goroutine hoàn tất
	wg.Wait()
}
