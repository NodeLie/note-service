FROM golang:1.25-alpine as builder

WORKDIR /app

#Копируем модули и кешируем
COPY go.mod go.sum ./
RUN go mod download

#Копируем весь код
COPY . .

#Собираем бинарник
RUN go build -o note-service ./cmd/main.go

#Финальный образ
FROM alpine:3.23

WORKDIR /app

COPY --from=builder /app/note-service .
COPY config/ ./config

EXPOSE 8080

CMD [ "./note-service" ]

