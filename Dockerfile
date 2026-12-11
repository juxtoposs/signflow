FROM golang:1.24 AS build
WORKDIR /src
RUN go install github.com/sqlc-dev/sqlc/cmd/sqlc@v1.27.0 && go install github.com/a-h/templ/cmd/templ@v0.3.857
COPY . .
RUN sqlc generate && templ generate && go mod tidy && CGO_ENABLED=0 go build -o /signflow .

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=build /signflow ./signflow
COPY static ./static
ENV UPLOAD_DIR=/data
CMD ["./signflow"]
