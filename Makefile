.PHONY: build clean
.SILENT: build

build:
	protoc --go_out=. \
	--go_opt=paths=source_relative \
	--go-grpc_out=. \
	--go-grpc_opt=paths=source_relative \
	./internal/api/conman.proto

	go build -o ./bin/ ./cmd/conmanctl ./cmd/conmand
	mv ./bin/conmanctl ./bin/conman

clean:
	rm -f ./bin/conman ./bin/conmand
