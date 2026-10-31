FROM golang:1.26.1-alpine as builder 

WORKDIR /app

COPY go.mod ./

COPY go.sum ./

RUN go mod download

COPY . .

RUN go mod tidy

RUN CGO_ENABLED=0 GOOS=linux go build -o /app/bot ./cmd/bot

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/bot /app/bot

CMD ["/app/bot"]