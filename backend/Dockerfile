FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/server ./cmd/server

FROM alpine:3.20
RUN adduser -D app && mkdir /data && chown app /data
USER app
COPY --from=build /out/server /server
ENV UPLOAD_DIR=/data/uploads
EXPOSE 8080
ENTRYPOINT ["/server"]
