FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=$TARGETARCH go build -trimpath -o /out/timebank ./cmd/server
FROM alpine:3.21
RUN addgroup -S app && adduser -S -G app app
COPY --from=build /out/timebank /usr/local/bin/timebank
USER app
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/timebank"]
