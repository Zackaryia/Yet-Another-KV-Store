proto:
	@mkdir -p kv-service/proto/kvstore api-service/proto/kvstore
	@export PATH=$$PATH:$$HOME/go/bin && \
	protoc --go_out=kv-service/proto/kvstore --go_opt=paths=source_relative \
		--go-grpc_out=kv-service/proto/kvstore --go-grpc_opt=paths=source_relative \
		--proto_path=proto kvstore.proto && \
	protoc --go_out=api-service/proto/kvstore --go_opt=paths=source_relative \
		--go-grpc_out=api-service/proto/kvstore --go-grpc_opt=paths=source_relative \
		--proto_path=proto kvstore.proto

build:
	docker-compose build

up:
	docker-compose up -d
	@echo "API running at http://localhost:8080"

down:
	docker-compose down

test:
	cd kv-service && go mod tidy && go test -v

clean:
	rm -rf kv-service/proto api-service/proto
	docker-compose down -v 2>/dev/null || true
