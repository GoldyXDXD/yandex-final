FROM golang:1.26 AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /scheduler .

FROM ubuntu:latest

WORKDIR /app
COPY --from=build /scheduler /app/scheduler
COPY web /app/web

RUN chmod +x /app/scheduler

ENV TODO_PORT=7540
ENV TODO_DBFILE=/data/scheduler.db

EXPOSE 7540

CMD ["/app/scheduler"]