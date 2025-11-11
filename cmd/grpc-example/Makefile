install:
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest

generate: clean
	protoc --go_out=. --go-grpc_out=. -I=$(PWD) proto/v1/helloworld.proto

clean:
	rm -rf gen