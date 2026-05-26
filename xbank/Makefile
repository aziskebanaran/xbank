BINARY_NAME=xbank
DAEMON_NAME=xbankd

all: build

build:
	@echo "🛠️  Membangun Engine XBank..."
	go build -o xbank ./cmd/xbank/bank.go
	go build -o xbankd ./cmd/xbankd/main.go
	@echo "✅ Binari tersedia di root directory!"

run-daemon:
	@echo "🏛️ Menjalankan XBank Daemon..."
	./$(DAEMON_NAME)

run-cli:
	@echo "🚀 Menjalankan XBank CLI..."
	./$(BINARY_NAME) $(args)

deps:
	@echo "📦 Mengunduh dependensi..."
	go mod tidy
