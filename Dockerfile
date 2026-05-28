FROM golang:alpine3.23 AS dev
LABEL authors="I777370"

WORKDIR /src

COPY . .

RUN go build "./cmd/server/main.go"

CMD ["./main"]