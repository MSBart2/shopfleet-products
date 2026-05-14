FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o products .

FROM alpine:3.19
WORKDIR /app
COPY --from=builder /app/products .
EXPOSE 3002
CMD ["./products"]
