# syntax=docker/dockerfile:1
FROM golangci/golangci-lint:v2.16.0 AS base

WORKDIR /app
COPY go.* ./
RUN go mod download
COPY . .
RUN go mod tidy 

FROM base AS lint
RUN golangci-lint run --timeout 10m0s ./...

FROM base AS test
RUN go test -v -coverprofile=cover.out ./...
RUN go tool cover -func=cover.out

FROM base AS builder
RUN CGO_ENABLED=0 GOOS=linux go build -o main .

FROM alpine:latest
WORKDIR /app
RUN touch .env
COPY --from=builder /app/main .
COPY --from=builder /app/data.sample ./data.sample
CMD ["./main"]