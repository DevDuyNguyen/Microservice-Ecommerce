FROM golang:1.27.0 AS build
WORKDIR /app
COPY go.sum go.mod /app/
RUN go mod download
COPY . /app/
RUN CGO_ENABLED=0 go build -o customer-service-message-relayer .

FROM alpine
WORKDIR /app
COPY --from=build /app/customer-service-message-relayer /app/
CMD ["./customer-service-message-relayer"]