package convert_video

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"

	"strings"

	customMinio "media-converter/src/minio"
	telegramBot "media-converter/src/telegram-bot"

	"github.com/hibiken/asynq"
)

func ConvertVideoHandler(ctx context.Context, t *asynq.Task) error {
	//B1: Log dữ liệu nhận được
	var input ConvertVideoDto

	//B2: Giải mã JSON payload vào struct ConvertVideoDto
	if err := json.Unmarshal(t.Payload(), &input); err != nil {
		telegramBot.SendMessage("parse json taskData fail: " + input.Path + " - " + err.Error())
		return nil
	}

	//Giai ma path cu
	lastDotIndex := strings.LastIndex(input.Path, ".")
	extFile := input.Path[lastDotIndex:]
	fileName := filepath.Base(input.Path)
	jsonFilePath := strings.ReplaceAll(input.Path, extFile, ".json")

	//Giai ma path moi
	newExtFile := ".mp4"
	newFileName := strconv.FormatInt(time.Now().Unix(), 10) + "_" + strings.ReplaceAll(fileName, extFile, newExtFile)
	newFilePath := strings.ReplaceAll(input.Path, fileName, newFileName)
	newJsonFilePath := strings.ReplaceAll(newFilePath, newExtFile, ".json")

	//B3: lay content cua file minio ve
	inputBuffer, err := customMinio.GetFileContentByPath(input.Path)
	if err != nil {
		telegramBot.SendMessage("get file from minio fail: " + input.Path + " - " + err.Error())
		return nil
	}

	//B4: Convert dinh dang video
	newFileName, err = ConvertVideoWithFfmpeg(inputBuffer, fileName, newFileName)
	if err != nil {
		telegramBot.SendMessage("convert video fail: " + input.Path + " - " + err.Error())
		return nil
	}
	// Gửi thông báo thành công sau khi convert
    telegramBot.SendMessage("Convert video thành công và chuẩn bị đẩy lên minio: " + newFileName)

	//B5: Day file video moi len minio
	err = customMinio.UploadFileToPath(newFileName, newFilePath, "video/mp4")
	if err != nil {
		telegramBot.SendMessage("upload new video to minio fail: " + err.Error())
		return nil
	}

	//B6: Day file json moi len minio
	jsonFileContent := `{
	  "sequences": [
	    {
	      "clips": [
	        {
	            "type": "source",
	            "path": "${streamingPath}/${bucket}${videoPath}"
	        }
	      ]
	    }
	  ]
	}`
	jsonFileContent = strings.ReplaceAll(jsonFileContent, "${streamingPath}", os.Getenv("MINIO_STREAMING_PATH"))
	jsonFileContent = strings.ReplaceAll(jsonFileContent, "${bucket}", os.Getenv("MINIO_BUCKET"))
	jsonFileContent = strings.ReplaceAll(jsonFileContent, "${videoPath}", newFilePath)

	err = customMinio.UploadBufferToPath(bytes.NewBufferString(jsonFileContent), newJsonFilePath, "application/json")
	if err != nil {
		telegramBot.SendMessage("upload json file to minio fail: " + input.Path + " - " + err.Error())
		return nil
	}
	
    telegramBot.SendMessage("Upload video và json file lên minio thành công: " + newFileName)
	//B7: Xoa file video cu khoi minio
	err = customMinio.CopyFile(input.Path, "/trash/"+strings.TrimPrefix(input.Path, "/"))
	if err != nil {
		telegramBot.SendMessage("copy old file in minio to trash fail: " + input.Path + " - " + err.Error())
		return nil
	}
	err = customMinio.RemoveFile(input.Path)
	if err != nil {
		telegramBot.SendMessage("remove old file in minio fail: " + input.Path + " - " + err.Error())
		return nil
	}

	//B8: Xoa file json cu khoi minio
	err = customMinio.CopyFile(jsonFilePath, "/trash/"+strings.TrimPrefix(jsonFilePath, "/"))
	if err != nil {
		telegramBot.SendMessage("copy old file in minio to trash fail: " + jsonFilePath + " - " + err.Error())
		return nil
	}
	err = customMinio.RemoveFile(jsonFilePath)
	if err != nil {
		telegramBot.SendMessage("remove old file in minio fail: " + jsonFilePath + " - " + err.Error())
		return nil
	}

	//B9: Gui du lieu ve cho callbackUrl
	data := map[string]interface{}{
		"oldPath":  input.Path,
		"newPath":  newFilePath,
		"fileName": newFileName,
		"fileType": "video",
	}
	jsonData, err := json.Marshal(data)
	if err != nil {
		telegramBot.SendMessage("parse data send to callback server fail: " + input.Path + " - " + err.Error())
		return nil
	}

	req, err := http.NewRequest("POST", input.CallbackUrl, bytes.NewBuffer(jsonData))
	if err != nil {
		telegramBot.SendMessage("send data to callback server fail: " + input.Path + " - " + err.Error())
		return nil
	}
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		telegramBot.SendMessage("send data to callback server fail: " + input.Path + " - " + err.Error())
		return nil
	}
	defer resp.Body.Close()
	
	telegramBot.SendMessage("Hoàn tất convert video: " + newFileName)
	return nil
}

func ConvertVideoWithFfmpeg(inputBuffer *bytes.Buffer, inputFileName string, outputFileName string) (string, error) {
	// Tạo tệp tạm thời từ inputBuffer
	tempInputFile, err := os.Create(inputFileName)
	if err != nil {
		return "", err
	}
	defer tempInputFile.Close()           // Đảm bảo file tạm thời được đóng khi hàm kết thúc
	defer os.Remove(tempInputFile.Name()) // Đảm bảo file tạm thời được xóa sau khi hàm kết thúc

	// Ghi inputBuffer vào tệp tạm thời
	_, err = tempInputFile.Write(inputBuffer.Bytes())
	if err != nil {
		return "", err
	}
	tempInputFile.Close() // Đóng tệp sau khi ghi xong

	// Tạo tệp đầu ra
	tempOutputFile, err := os.Create(outputFileName)
	if err != nil {
		return "", err
	}
	tempOutputFile.Close() // Đóng tệp đầu ra tạm thời

	// Tạo lệnh ffmpeg để chuyển đổi video thành mp4 với codec h264
	cmd := exec.Command(
		"ffmpeg", "-y", "-i", tempInputFile.Name(),
		"-threads", "1",
		"-preset", "veryfast",
		"-c:v", "libx264",
		"-c:a", "aac",
		"-movflags", "+faststart",
		"-f", "mp4",
		tempOutputFile.Name(),
	)

	// Thực thi lệnh ffmpeg
	if err := cmd.Run(); err != nil {
		return "", err
	}

	// Trả về đường dẫn của tệp đầu ra
	return outputFileName, nil
}
