FROM golang:1.27.0 AS build
WORKDIR /app
COPY go.sum go.mod /app/
RUN go mod download
COPY . /app/
RUN CGO_ENABLED=0 go build -o customer-service .

FROM alpine
WORKDIR /app
COPY --from=build /app/customer-service /app/
CMD ["./notification-service"]