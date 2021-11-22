FROM golang:1.22 AS build
WORKDIR /app
COPY . .
RUN go build -o /bin/server ./cmd/server

FROM gcr.io/distroless/base
COPY --from=build /bin/server /server
CMD ["/server"]
