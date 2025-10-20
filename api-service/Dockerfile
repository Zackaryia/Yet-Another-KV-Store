FROM golang:1.23-alpine AS build

RUN apk add --no-cache protobuf git
RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
RUN go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

WORKDIR /app
COPY proto proto
RUN mkdir -p api-service/proto/kvstore
RUN protoc --go_out=api-service/proto/kvstore --go_opt=paths=source_relative \
    --go-grpc_out=api-service/proto/kvstore --go-grpc_opt=paths=source_relative \
    --proto_path=proto kvstore.proto

COPY api-service/*.go api-service/
COPY api-service/go.mod api-service/
WORKDIR /app/api-service
RUN go mod tidy && go build -o /api-service

FROM alpine:latest
COPY --from=build /api-service /api-service
EXPOSE 8080
CMD ["/api-service"]
