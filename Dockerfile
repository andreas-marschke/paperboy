FROM golang:1.26.2

WORKDIR /opt/paperboy

COPY go.mod go.sum ./

RUN go mod download && go mod verify

COPY . .

RUN go build -o ./paperboy ./cli/main.go

ENTRYPOINT ["./paperboy"]
