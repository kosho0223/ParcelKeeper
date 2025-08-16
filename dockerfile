FROM golang:1.24-alpine

# ビルドに必要なパッケージを追加（gcc, musl-dev, libc-devなど）
RUN apk update && apk add --no-cache git gcc musl-dev

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# cgo有効化のため環境変数を設定してビルド
ENV CGO_ENABLED=1
RUN go build -o parcelkeeper main.go

EXPOSE 8080

CMD ["/app/parcelkeeper"]
