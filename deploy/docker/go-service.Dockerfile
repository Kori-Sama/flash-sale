FROM golang:1.24.3 AS builder

ARG SERVICE_PATH
WORKDIR /workspace

COPY go.mod go.sum ./
ENV GOPROXY=https://goproxy.cn,direct
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o /out/service ./${SERVICE_PATH}

FROM gcr.io/distroless/base-debian12

COPY --from=builder /out/service /service
ENTRYPOINT ["/service"]