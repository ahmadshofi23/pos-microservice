FROM golang:1.25.4

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o transaction-service

EXPOSE 8083
CMD ["./transaction-service"]
