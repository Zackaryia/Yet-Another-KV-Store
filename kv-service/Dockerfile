FROM golang:1.23-alpine AS build

RUN apk add --no-cache protobuf git
RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
RUN go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

WORKDIR /app
COPY proto proto
RUN mkdir -p kv-service/proto/kvstore
RUN protoc --go_out=kv-service/proto/kvstore --go_opt=paths=source_relative \
    --go-grpc_out=kv-service/proto/kvstore --go-grpc_opt=paths=source_relative \
    --proto_path=proto kvstore.proto

COPY kv-service/*.go kv-service/
COPY kv-service/go.mod kv-service/
WORKDIR /app/kv-service
RUN go mod tidy && go build -o /kv-service

FROM alpine:latest
COPY --from=build /kv-service /kv-service
EXPOSE 50051
CMD ["/kv-service"]
