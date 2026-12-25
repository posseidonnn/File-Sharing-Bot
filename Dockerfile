FROM golang:alpine AS build
WORKDIR /src
COPY . .
RUN go mod tidy && CGO_ENABLED=0 go build -ldflags="-s -w" -o /bot .

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
COPY --from=build /bot /bot
CMD ["/bot"]
