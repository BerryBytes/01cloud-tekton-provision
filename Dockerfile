# syntax=docker/dockerfile:1
FROM golangci/golangci-lint:v2.16.0 AS base
ENV GOPRIVATE=github.com/berrybytes/01cloud-store
RUN mkdir -p -m 0600 ~/.ssh && ssh-keyscan -t rsa github.com >> ~/.ssh/known_hosts
RUN git config --global url."ssh://git@github.com/".insteadOf "https://github.com/"

WORKDIR /app
COPY go.* ./
RUN --mount=type=ssh go mod download
COPY . .
RUN --mount=type=ssh go mod tidy 

FROM base AS lint
RUN golangci-lint run --timeout 10m0s ./...

FROM base AS test
RUN go test -v -coverprofile=cover.out ./...
RUN go tool cover -func=cover.out

FROM base AS builder
RUN --mount=type=ssh CGO_ENABLED=0 GOOS=linux go build -o main .

FROM alpine:latest
WORKDIR /app
RUN touch .env
COPY --from=builder /app/main .
COPY --from=builder /app/data.sample ./data.sample
CMD ["./main"]