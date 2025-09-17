FROM golang:1.24.2

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod tidy

COPY . .

EXPOSE 50053

CMD ["go", "run", "cmd/main.go"]
