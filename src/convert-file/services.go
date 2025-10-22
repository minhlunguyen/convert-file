package convert_file

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/hibiken/asynq"

	customMinio "media-converter/src/minio"
	telegramBot "media-converter/src/telegram-bot"
)

func ConvertFileHandler(ctx context.Context, t *asynq.Task) error {
	//B1: Log dữ liệu nhận được
	var input ConvertFileDto

	//B2: Giải mã JSON payload vào struct ConvertFileDto
	if err := json.Unmarshal(t.Payload(), &input); err != nil {
		telegramBot.SendMessage("parse json taskData fail: " + input.Path + " - " + err.Error())
		return nil
	}

	//Giai ma path cu
	lastDotIndex := strings.LastIndex(input.Path, ".")
	extFile := input.Path[lastDotIndex:]
	fileName := filepath.Base(input.Path)

	//B3: lay content cua file minio ve
	inputBuffer, err := customMinio.GetFileContentByPath(input.Path)
	if err != nil {
		telegramBot.SendMessage("get file from minio fail: " + input.Path + " - " + err.Error())
		return nil
	}

	//B4: Convert cho tung loai file ve dang pdf
	pdfFile, err := os.Create(strings.ReplaceAll(fileName, extFile, ".pdf"))
	if err != nil {
		telegramBot.SendMessage("create file pdf fail: " + input.Path + " - " + err.Error())
		return nil
	}
	defer pdfFile.Close()
	defer os.Remove(pdfFile.Name())

	switch extFile {
	case ".doc":
	case ".docx":
		err = ConvertDocxToPdf(inputBuffer, fileName, pdfFile, extFile)
		if err != nil {
			telegramBot.SendMessage("Convert file fail: " + input.Path + " - " + err.Error())
			return nil
		}
	case ".pdf":
		_, err = pdfFile.Write(inputBuffer.Bytes())
		if err != nil {
			telegramBot.SendMessage("push buffer to file: " + input.Path + " - " + err.Error())
			return nil
		}
	default:
		telegramBot.SendMessage("Convert file fail: " + input.Path + " is not supported")
		return nil
	}

	//Tao thu muc moi de chua anh
	imagePdfDir := strings.ReplaceAll(pdfFile.Name(), ".pdf", "")
	if _, err := os.Stat(imagePdfDir); !os.IsNotExist(err) {
		err = os.RemoveAll(imagePdfDir)
		if err != nil {
			return err
		}
	}
	err = os.Mkdir(imagePdfDir, os.ModePerm)
	if err != nil {
		return err
	}
	defer os.RemoveAll(imagePdfDir)

	//B5: Convert pdf thanh list anh
	// Nếu thư mục tồn tại, xóa nó cùng tất cả nội dung bên trong
	err = ConvertPdfToImages(pdfFile.Name(), imagePdfDir+"/")
	if err != nil {
		telegramBot.SendMessage("convert file pdf fail: " + input.Path + " - " + err.Error())
		return nil
	}

	//B6: Copy tung file anh len minio
	totalPage := 0
	entries, err := os.ReadDir(imagePdfDir)

	if err != nil {
		telegramBot.SendMessage("get list file fail: " + input.Path + " - " + err.Error())
		return nil
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			totalPage = totalPage + 1
			err = customMinio.UploadFileToPath(imagePdfDir+"/"+entry.Name(), strings.ReplaceAll(input.Path, fileName, imagePdfDir+"/"+strconv.Itoa(totalPage)+".jpg"), "image/jpeg")
			if err != nil {
				telegramBot.SendMessage("upload new video to minio fail: " + input.Path + " - " + err.Error())
				return nil
			}
		}
	}

	//B7: Gui du lieu ve cho server gui request
	data := map[string]interface{}{
		"path":      input.Path,
		"totalPage": totalPage,
		"fileType":  "file",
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

	telegramBot.SendMessage("Hoàn tất convert file: " + input.Path)

	return nil
}

func ConvertDocxToPdf(inputBuffer *bytes.Buffer, inputFileName string, outputFile *os.File, inputFileExt string) error {
	tempFile, err := os.Create(strconv.FormatInt(time.Now().Unix(), 10) + "_" + inputFileName)
	if err != nil {
		return err
	}
	defer tempFile.Close()
	defer os.Remove(tempFile.Name())

	_, err = tempFile.Write(inputBuffer.Bytes())
	if err != nil {
		return err
	}
	defer tempFile.Close()

	cmd := exec.Command("soffice", "--headless", "--convert-to", "pdf", tempFile.Name(), "--outdir", "./")
	if err := cmd.Run(); err != nil {
		return err
	}

	// Mở file cũ
	oldFile, err := os.Open(strings.ReplaceAll(tempFile.Name(), inputFileExt, ".pdf"))
	if err != nil {
		return err
	}
	defer oldFile.Close()
	defer os.Remove(oldFile.Name())

	// Sao chép nội dung từ file cũ sang file mới
	_, err = io.Copy(outputFile, oldFile)
	if err != nil {
		return err
	}
	defer oldFile.Close()
	defer outputFile.Close()

	return nil
}

func ConvertPdfToImages(pdfPath string, outputDir string) error {
	// Command sử dụng pdftoppm
	cmd := exec.Command(
		"pdftoppm",
		"-r", "300", // Đặt DPI
		"-jpeg",   // Định dạng ảnh
		pdfPath,   // Tệp PDF đầu vào
		outputDir, // Đường dẫn đầu ra (prefix của file)
	)

	// Chạy lệnh
	if err := cmd.Run(); err != nil {
		return err
	}

	return nil
}
