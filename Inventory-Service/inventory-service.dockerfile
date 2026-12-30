FROM golang:1.27.0 AS build
WORKDIR /app
COPY go.sum go.mod /app/
RUN go mod download
COPY . /app/
RUN CGO_ENABLED=0 go build -o inventory-service .

FROM alpine
WORKDIR /app
COPY --from=build /app/inventory-service /app/
CMD ["./inventory-service"]
