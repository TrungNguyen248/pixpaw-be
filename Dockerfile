# Stage 1: Build
FROM golang:1.22-alpine AS builder

# Cài đặt git và make (nếu cần)
RUN apk add --no-cache git make

WORKDIR /app

# Copy go mod và sum để tải thư viện trước (tận dụng cache layer của Docker)
COPY go.mod go.sum ./
RUN go mod download

# Copy toàn bộ source code
COPY . .

# Build ứng dụng (tắt CGO để chạy trên Alpine nhẹ nhất)
RUN CGO_ENABLED=0 GOOS=linux go build -o main .

# Stage 2: Run
FROM alpine:latest

# Cài đặt CA certificates để gọi API bên ngoài (Cloudinary, v.v.)
RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy file binary từ stage builder
COPY --from=builder /app/main .

# Copy file .env nếu bạn không dùng docker-compose env_file (Khuyên dùng docker-compose)
# COPY .env .

# Expose port (Backend của bạn thường chạy 8080)
EXPOSE 8080

# Chạy ứng dụng
CMD ["./main"]