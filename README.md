# Media Converter Service

A high-performance microservice application built with Go for converting video and document files. This service provides REST APIs for file conversion operations with support for various formats, featuring asynchronous processing, cloud storage integration, and real-time notifications.

## 🚀 Features

- **Video Conversion**: Support for MP4, AVI, MOV, WMV, FLV, MKV formats
- **Document Conversion**: PDF, DOC, DOCX, TXT, RTF file processing
- **Cloud Storage**: MinIO integration for scalable file storage
- **Background Processing**: Redis-based queue system for asynchronous operations
- **Real-time Notifications**: Discord/Telegram bot integration for status updates
- **Containerized**: Full Docker support with multi-stage builds
- **High Performance**: Concurrent processing with configurable worker pools
- **Health Monitoring**: Built-in health check endpoints

## 🏗️ Architecture

The service follows a microservices architecture with the following components:

- **API Gateway**: RESTful API endpoints for file upload and conversion requests
- **Queue System**: Redis-based job queue for background processing
- **File Storage**: MinIO for cloud-native file storage
- **Notification Service**: Discord/Telegram integration for real-time updates
- **Worker Pool**: Concurrent processing of conversion tasks

## 📋 Prerequisites

- Docker and Docker Compose
- Go 1.23+ (for local development)
- Redis server
- MinIO server (or compatible S3 storage)

## 🚀 Quick Start

### Using Docker (Recommended)

```bash
# Clone the repository
git clone <repository-url>
cd media-converter

# Copy and configure environment
cp .env.example .env
# Edit .env with your configuration

# Start the service
docker compose up -d
```

### Local Development

```bash
# Install dependencies
cd src
go mod tidy

# Set up environment variables
cp ../.env.example ../.env
# Edit .env with your configuration

# Run the service
go run main.go
```

## ⚙️ Configuration

Create a `.env` file based on `.env.example`:

```env
# Application Configuration
APP_PORT=3005
LOG_LEVEL=info

# Redis Configuration
REDIS_URL=localhost:6379
REDIS_PASSWORD=your_redis_password

# MinIO Configuration
MINIO_ENDPOINT=localhost:9000
MINIO_ACCESS_KEY=your_access_key
MINIO_SECRET_KEY=your_secret_key
MINIO_USE_SSL=false
MINIO_BUCKET_NAME=your_bucket_name

# Notification Configuration
DISCORD_BOT_TOKEN=your_discord_bot_token
DISCORD_CHANNEL_ID=your_channel_id

# File Processing
MAX_FILE_SIZE=100MB
ALLOWED_VIDEO_FORMATS=mp4,avi,mov,wmv,flv,mkv
ALLOWED_DOCUMENT_FORMATS=pdf,doc,docx,txt,rtf
```

## 📡 API Endpoints

### Video Conversion

- `POST /convert-video` - Convert video files
  - **Body**: `{"inputPath": "path/to/input.mp4", "outputFormat": "mp4", "quality": "high"}`

### Document Conversion

- `POST /convert-file` - Convert document files
  - **Body**: `{"inputPath": "path/to/input.pdf", "outputFormat": "docx"}`

### Health Check

- `GET /health` - Service health status

## 🔧 Development

### Project Structure

```
src/
├── main.go                 # Application entry point
├── convert-video/          # Video conversion service
├── convert-file/           # Document conversion service
├── queue/                  # Redis queue management
├── minio/                  # Cloud storage integration
├── telegram-bot/           # Notification service
└── constants/              # Shared constants
```

### Building from Source

```bash
# Install dependencies
go mod tidy

# Build the application
go build -o media-converter src/main.go

# Run tests
go test ./...
```

### Docker Development

```bash
# Build the Docker image
docker build -t media-converter .

# Run with custom configuration
docker run -p 3005:3005 --env-file .env media-converter
```

## 🐳 Docker Configuration

The service includes a multi-stage Dockerfile optimized for production:

- **Builder Stage**: Go compilation with dependency caching
- **Runtime Stage**: Alpine Linux with FFmpeg and LibreOffice
- **Font Support**: Comprehensive font library for document processing

## 📊 Performance

- **Concurrent Processing**: Configurable worker pool (default: 10 workers)
- **Memory Efficient**: Streaming file processing for large files
- **Scalable**: Horizontal scaling with Redis queue
- **Fast**: Optimized Go routines for high throughput

## 🔒 Security

- Environment-based configuration
- No hardcoded credentials
- Input validation and sanitization
- Secure file handling

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🆘 Support

For support and questions:

- Create an issue in the GitHub repository
- Check the documentation in the `/docs` folder
- Review the API documentation

## 🔄 Changelog

### v1.0.0

- Initial release
- Video and document conversion support
- Docker containerization
- Redis queue integration
- Discord/Telegram notifications
