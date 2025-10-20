# Yet Another KV Store

This is a simple Go KV store with a Json REST API frontend and gRPC backend for communication between the API and the KV store. The REST API is documented below.

## KV Store API

REST API for key-value storage backed by gRPC.

### Health Check
```bash
curl http://localhost:8080/health
> {"status":"ok"}
```

### Set Key
```bash
curl -X POST http://localhost:8080/kv \
  -H "Content-Type: application/json" \
  -d '{"key": "mykey", "value": "myvalue"}'
> {"message":"ok","success":true}
```

### Get Key
```bash
curl http://localhost:8080/kv/mykey
> {"found":true,"message":"ok","value":"myvalue"}
```

### Delete Key
```bash
curl -X DELETE http://localhost:8080/kv/mykey
> {"message":"ok","success":true}
```

## Run

There is a docker-compose.yml file that can be used to run the services.

```bash
make build
make up
```

You can also run the services manually:

```bash
go run kv-service/main.go
```

And for the API service:
```bash
go run api-service/main.go
```

## Testing

To test the kv-service backend, you can run command:

```bash
make test
```

To test the api-service backend, you can run command:

```bashd
./test-api.sh
```

