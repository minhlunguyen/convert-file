package convert_video

import (
	"encoding/json"
	"net/http"
	"os"

	constants "media-converter/src/constants"
	telegramBot "media-converter/src/telegram-bot"

	"github.com/gin-gonic/gin"
	validator "github.com/go-playground/validator/v10"
	"github.com/hibiken/asynq"
)

func SetupRoutes(router *gin.Engine) {
	// Route xử lý convert video
	router.POST("/convert-video", func(c *gin.Context) {
		//B1: convert json cho body data
		var input ConvertVideoDto
		if err := c.ShouldBindJSON(&input); err != nil {
			telegramBot.SendMessage("convert json input fail: " + input.Path + " - " + err.Error())
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		//B2: validate body data
		validate := validator.New()
		if err := validate.Struct(input); err != nil {
			telegramBot.SendMessage("validate input data fail: " + input.Path + " - " + err.Error())
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		//B3: Serialize payload
		taskData, err := json.Marshal(input)
		if err != nil {
			telegramBot.SendMessage("stringify for taskData fail: " + input.Path + " - " + err.Error())
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// Khởi tạo Asynq client
		client := asynq.NewClient(asynq.RedisClientOpt{
			Addr:     os.Getenv("REDIS_URL"),
			Password: os.Getenv("REDIS_PASSWORD"),
		})
		defer client.Close()

		//B4: Tạo task và thêm vào queue
		task := asynq.NewTask(constants.CONVERT_VIDEO, taskData)
		if _, err := client.Enqueue(task); err != nil {
			telegramBot.SendMessage("add task queue fail: " + input.Path + " - " + err.Error())
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Task added to queue"})
	})
}
