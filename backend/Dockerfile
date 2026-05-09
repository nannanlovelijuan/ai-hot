FROM golang:1.23-alpine AS builder
ARG CMD_TARGET=api
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -o /bin/app ./cmd/${CMD_TARGET}/main.go

FROM alpine:3.20
RUN apk add --no-cache tzdata ca-certificates
COPY --from=builder /bin/app /bin/app
ENTRYPOINT ["/bin/app"]
