FROM golang:1.20-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /bin/myapp ./cmd/server

FROM alpine:3.18
COPY --from=builder /bin/myapp /bin/myapp
EXPOSE 8080 50051
CMD ["/bin/myapp"]
    