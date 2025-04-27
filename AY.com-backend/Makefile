user-proto:
	@protoc \
		--proto_path=protobuf "protobuf/users.proto" \
		--go_out=./user-service/pb \
		--go_opt=paths=source_relative \
		--go-grpc_out=./user-service/pb \
		--go-grpc_opt=paths=source_relative