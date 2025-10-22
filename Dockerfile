# Sử dụng Go base image để build ứng dụng
FROM golang:alpine3.21 AS builder

# Thiết lập thư mục làm việc trong container
WORKDIR /app

# Sao chép go.mod và go.sum trước để cache các phụ thuộc
COPY ./src/go.mod ./src/go.sum ./

# Cài đặt các phụ thuộc
RUN go mod tidy

# Sao chép mã nguồn Go vào trong container
COPY ./src /app
# COPY .env.prod /app/.env

# Build ứng dụng Go và chỉ định file thực thi là "main"
RUN go build -o main .

# Kiểm tra nếu file main đã được tạo ra sau khi build
RUN ls -la /app

# Đảm bảo quyền thực thi cho thư mục và tất cả các file
RUN chmod -R 755 /app

# Tạo một image mới từ alpine, thêm ffmpeg và copy ứng dụng Go đã build vào
FROM alpine:latest

# Cài đặt các gói cần thiết
RUN apk add --no-cache ffmpeg poppler-utils libreoffice

# Cài đặt các font cần thiết
RUN apk add --no-cache fontconfig 
RUN apk add --no-cache msttcorefonts-installer
RUN apk add --no-cache font-terminus font-inconsolata font-dejavu font-noto font-noto-cjk font-awesome font-noto-extra
RUN apk add --no-cache font-vollkorn font-misc-cyrillic font-mutt-misc font-screen-cyrillic font-winitzki-cyrillic font-cronyx-cyrillic
RUN apk add --no-cache font-noto-thai font-noto-tibetan font-ipa font-sony-misc font-jis-misc font-isas-misc font-arabic-misc 
RUN apk add --no-cache font-noto-arabic font-noto-armenian font-noto-cherokee font-noto-devanagari font-noto-ethiopic font-noto-georgian font-noto-hebrew font-noto-lao font-noto-malayalam font-noto-tamil font-noto-thaana

# Chạy lệnh config font
RUN update-ms-fonts
RUN fc-cache -fv

# Sao chép toàn bộ thư mục /app từ builder vào container cuối cùng
COPY --from=builder /app /app

# Kiểm tra lại nếu file main và thư mục src có trong container
RUN ls -la /app

# Mở cổng (nếu cần)
EXPOSE 3005

# Chạy ứng dụng Go
CMD ["/app/main"]