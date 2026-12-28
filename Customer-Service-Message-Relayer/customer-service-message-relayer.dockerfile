
FROM golang:1.27.0 AS build_dev
WORKDIR /app
COPY go.sum go.mod /app/
RUN go mod download
COPY . /app/
RUN CGO_ENABLED=0 go build -gcflags="all=-N -l" -o customer-service-message-relayer .

FROM golang:1.27.0 AS dev
RUN go install github.com/go-delve/delve/cmd/dlv@v1.28.0
WORKDIR /app
COPY --from=build_dev /app/customer-service-message-relayer /app/
EXPOSE 2345
CMD ["dlv", "exec", "/app/customer-service-message-relayer", "--headless", "--listen=:2345", "--api-version=2", "--accept-multiclient", "--continue"]

FROM golang:1.27.0 AS build_production
WORKDIR /app
COPY go.sum go.mod /app/
RUN go mod download
COPY . /app/
RUN CGO_ENABLED=0 go build -o customer-service-message-relayer .

FROM alpine AS production
WORKDIR /app
COPY --from=build /app/customer-service-message-relayer /app/
CMD ["./customer-service-message-relayer"]