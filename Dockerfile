FROM golang:1.26-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /bin/dev-resume-mcp-server ./cmd/server

FROM alpine:3.19

RUN apk add --no-cache ca-certificates
COPY --from=builder /bin/dev-resume-mcp-server /usr/local/bin/dev-resume-mcp-server

EXPOSE 8080
ENTRYPOINT ["dev-resume-mcp-server"]
CMD ["--transport", "http", "--port", "8080"]
