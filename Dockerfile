FROM golang:1.24.5

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

# CMD ["go", "run", "cmd/main.go"]
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o main cmd/main.go

CMD ["./main"]
