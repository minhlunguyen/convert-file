package custom_minio

import (
	"bytes"
	"context"
	"io"
	"net"
	"net/http"
	"strings"

	"os"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

func GetFileContentByPath(path string) (*bytes.Buffer, error) {
	path = strings.TrimPrefix(path, "/")

	// Tạo custom HTTP transport mà không có timeout
	customTransport := &http.Transport{
		DialContext: (&net.Dialer{
			Timeout:   0, // 0 có nghĩa là không có timeout khi dial
			KeepAlive: 0,
		}).DialContext,
		ResponseHeaderTimeout: 0, // 0 có nghĩa là không timeout khi chờ header phản hồi
	}

	minioClient, err := minio.New(os.Getenv("MINIO_ENDPOINT"), &minio.Options{
		Creds:     credentials.NewStaticV4(os.Getenv("MINIO_ACCESS_KEY"), os.Getenv("MINIO_SECRET_KEY"), ""),
		Secure:    true,
		Transport: customTransport,
	})
	if err != nil {
		return nil, err
	}

	obj, err := minioClient.GetObject(context.Background(), os.Getenv("MINIO_BUCKET"), path, minio.GetObjectOptions{})
	if err != nil {
		return nil, err
	}
	defer obj.Close()

	// Đọc dữ liệu vào buffer
	buf := new(bytes.Buffer)
	_, err = io.Copy(buf, obj)
	if err != nil {
		return nil, err
	}

	return buf, nil
}

func UploadFileToPath(filePath string, path string, contentType string) error {
	defer os.Remove(filePath)

	path = strings.TrimPrefix(path, "/")

	// Tạo custom HTTP transport mà không có timeout
	customTransport := &http.Transport{
		DialContext: (&net.Dialer{
			Timeout:   0, // 0 có nghĩa là không có timeout khi dial
			KeepAlive: 0,
		}).DialContext,
		ResponseHeaderTimeout: 0, // 0 có nghĩa là không timeout khi chờ header phản hồi
	}

	minioClient, err := minio.New(os.Getenv("MINIO_ENDPOINT"), &minio.Options{
		Creds:     credentials.NewStaticV4(os.Getenv("MINIO_ACCESS_KEY"), os.Getenv("MINIO_SECRET_KEY"), ""),
		Secure:    true,
		Transport: customTransport,
	})
	if err != nil {
		return err
	}

	// Mở file để đọc
	file, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer file.Close() // Đảm bảo đóng file khi kết thúc

	_, err = minioClient.PutObject(context.Background(), os.Getenv("MINIO_BUCKET"), path, file, -1, minio.PutObjectOptions{ContentType: contentType})
	return err
}

func UploadBufferToPath(buffer *bytes.Buffer, path string, contentType string) error {
	path = strings.TrimPrefix(path, "/")

	// Tạo custom HTTP transport mà không có timeout
	customTransport := &http.Transport{
		DialContext: (&net.Dialer{
			Timeout:   0, // 0 có nghĩa là không có timeout khi dial
			KeepAlive: 0,
		}).DialContext,
		ResponseHeaderTimeout: 0, // 0 có nghĩa là không timeout khi chờ header phản hồi
	}

	minioClient, err := minio.New(os.Getenv("MINIO_ENDPOINT"), &minio.Options{
		Creds:     credentials.NewStaticV4(os.Getenv("MINIO_ACCESS_KEY"), os.Getenv("MINIO_SECRET_KEY"), ""),
		Secure:    true,
		Transport: customTransport,
	})
	if err != nil {
		return err
	}

	_, err = minioClient.PutObject(context.Background(), os.Getenv("MINIO_BUCKET"), path, buffer, int64(buffer.Len()), minio.PutObjectOptions{ContentType: contentType})
	return err
}

func CopyFile(fromPath string, toPath string) error {
	fromPath = strings.TrimPrefix(fromPath, "/")
	toPath = strings.TrimPrefix(toPath, "/")

	// Tạo custom HTTP transport mà không có timeout
	customTransport := &http.Transport{
		DialContext: (&net.Dialer{
			Timeout:   0, // 0 có nghĩa là không có timeout khi dial
			KeepAlive: 0,
		}).DialContext,
		ResponseHeaderTimeout: 0, // 0 có nghĩa là không timeout khi chờ header phản hồi
	}

	minioClient, err := minio.New(os.Getenv("MINIO_ENDPOINT"), &minio.Options{
		Creds:     credentials.NewStaticV4(os.Getenv("MINIO_ACCESS_KEY"), os.Getenv("MINIO_SECRET_KEY"), ""),
		Secure:    true,
		Transport: customTransport,
	})
	if err != nil {
		return err
	}

	_, err = minioClient.CopyObject(context.Background(), minio.CopyDestOptions{
		Bucket: os.Getenv("MINIO_BUCKET"),
		Object: toPath,
	}, minio.CopySrcOptions{
		Bucket: os.Getenv("MINIO_BUCKET"),
		Object: fromPath,
	})
	return err
}

func RemoveFile(path string) error {
	path = strings.TrimPrefix(path, "/")

	// Tạo custom HTTP transport mà không có timeout
	customTransport := &http.Transport{
		DialContext: (&net.Dialer{
			Timeout:   0, // 0 có nghĩa là không có timeout khi dial
			KeepAlive: 0,
		}).DialContext,
		ResponseHeaderTimeout: 0, // 0 có nghĩa là không timeout khi chờ header phản hồi
	}

	minioClient, err := minio.New(os.Getenv("MINIO_ENDPOINT"), &minio.Options{
		Creds:     credentials.NewStaticV4(os.Getenv("MINIO_ACCESS_KEY"), os.Getenv("MINIO_SECRET_KEY"), ""),
		Secure:    true,
		Transport: customTransport,
	})
	if err != nil {
		return err
	}

	err = minioClient.RemoveObject(context.Background(), os.Getenv("MINIO_BUCKET"), path, minio.RemoveObjectOptions{ForceDelete: true})
	return err
}
