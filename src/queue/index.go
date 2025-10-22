package queue

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/hibiken/asynq"

	constants "media-converter/src/constants"
	convertFile "media-converter/src/convert-file"
	convertVideo "media-converter/src/convert-video"
)

func StartConsumer() {
	// Tạo một kênh để nhận tín hiệu
	signalChannel := make(chan os.Signal, 1)
	signal.Notify(signalChannel, syscall.SIGTERM, syscall.SIGINT)

	// Tạo server Asynq để lắng nghe queue
	server := asynq.NewServer(
		asynq.RedisClientOpt{
			Addr:     os.Getenv("REDIS_URL"),
			Password: os.Getenv("REDIS_PASSWORD"),
		},
		asynq.Config{
			Concurrency: 10, // Số lượng worker chạy song song
		},
	)

	// Đăng ký handler cho từng loại task
	mux := asynq.NewServeMux()
	mux.HandleFunc(constants.CONVERT_VIDEO, convertVideo.ConvertVideoHandler)
	mux.HandleFunc(constants.CONVERT_FILE, convertFile.ConvertFileHandler)

	// Chạy worker
	go func() {
		log.Println("Starting Asynq Consumer...")
		if err := server.Run(mux); err != nil {
			log.Printf("Asynq server stopped with error: %v", err)
		}
	}()

	// Chờ tín hiệu từ hệ thống
	<-signalChannel

	// Dừng server Asynq
	server.Shutdown()
}
