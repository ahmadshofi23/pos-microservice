FROM golang:1.22
FROM golang:1.25.4

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o product-service

EXPOSE 8082
CMD ["./product-service"]
