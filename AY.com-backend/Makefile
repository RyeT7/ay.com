user-proto:
	@protoc \
		--proto_path=protobuf "protobuf/users.proto" \
		--go_out=./user-service/pb/user \
		--go_opt=paths=source_relative \
		--go-grpc_out=./user-service/pb/user \
		--go-grpc_opt=paths=source_relative
	@protoc \
		--proto_path=protobuf "protobuf/media.proto" \
		--go_out=./user-service/pb/media \
		--go_opt=paths=source_relative \
		--go-grpc_out=./user-service/pb/media \
		--go-grpc_opt=paths=source_relative
	@protoc \
		--proto_path=protobuf "protobuf/interaction.proto" \
		--go_out=./user-service/pb/interaction \
		--go_opt=paths=source_relative \
		--go-grpc_out=./user-service/pb/interaction \
		--go-grpc_opt=paths=source_relative

auth-proto:
	@protoc \
		--proto_path=protobuf "protobuf/auth.proto" \
		--go_out=./auth-service/pb/auth \
		--go_opt=paths=source_relative \
		--go-grpc_out=./auth-service/pb/auth \
		--go-grpc_opt=paths=source_relative
	@protoc \
		--proto_path=protobuf "protobuf/users.proto" \
		--go_out=./auth-service/pb/user \
		--go_opt=paths=source_relative \
		--go-grpc_out=./auth-service/pb/user \
		--go-grpc_opt=paths=source_relative
	@protoc \
		--proto_path=protobuf "protobuf/email.proto" \
		--go_out=./auth-service/pb/email \
		--go_opt=paths=source_relative \
		--go-grpc_out=./auth-service/pb/email \
		--go-grpc_opt=paths=source_relative \

email-proto:
	@protoc \
		--proto_path=protobuf "protobuf/email.proto" \
		--go_out=./email-service/pb \
		--go_opt=paths=source_relative \
		--go-grpc_out=./email-service/pb \
		--go-grpc_opt=paths=source_relative

media-proto:
	@protoc \
		--proto_path=protobuf "protobuf/media.proto" \
		--go_out=./media-service/pb/media \
		--go_opt=paths=source_relative \
		--go-grpc_out=./media-service/pb/media \
		--go-grpc_opt=paths=source_relative

tweet-proto:
	@protoc \
		--proto_path=protobuf "protobuf/tweet.proto" \
		--go_out=./tweet-service/pb/tweet \
		--go_opt=paths=source_relative \
		--go-grpc_out=./tweet-service/pb/tweet \
		--go-grpc_opt=paths=source_relative
	@protoc \
		--proto_path=protobuf "protobuf/users.proto" \
		--go_out=./tweet-service/pb/users \
		--go_opt=paths=source_relative \
		--go-grpc_out=./tweet-service/pb/users \
		--go-grpc_opt=paths=source_relative
	@protoc \
		--proto_path=protobuf "protobuf/media.proto" \
		--go_out=./tweet-service/pb/media \
		--go_opt=paths=source_relative \
		--go-grpc_out=./tweet-service/pb/media \
		--go-grpc_opt=paths=source_relative
	@protoc \
		--proto_path=protobuf "protobuf/interaction.proto" \
		--go_out=./tweet-service/pb/interaction \
		--go_opt=paths=source_relative \
		--go-grpc_out=./tweet-service/pb/interaction \
		--go-grpc_opt=paths=source_relative

interaction-proto:
	@protoc \
		--proto_path=protobuf "protobuf/interaction.proto" \
		--go_out=./interaction-service/pb/interaction \
		--go_opt=paths=source_relative \
		--go-grpc_out=./interaction-service/pb/interaction \
		--go-grpc_opt=paths=source_relative
	@protoc \
		--proto_path=protobuf "protobuf/tweet.proto" \
		--go_out=./interaction-service/pb/tweet \
		--go_opt=paths=source_relative \
		--go-grpc_out=./interaction-service/pb/tweet \
		--go-grpc_opt=paths=source_relative

chat-proto:
	@protoc \
		--proto_path=protobuf "protobuf/chat.proto" \
		--go_out=./chat-service/pb/chat \
		--go_opt=paths=source_relative \
		--go-grpc_out=./chat-service/pb/chat \
		--go-grpc_opt=paths=source_relative
	@protoc \
		--proto_path=protobuf "protobuf/media.proto" \
		--go_out=./chat-service/pb/media \
		--go_opt=paths=source_relative \
		--go-grpc_out=./chat-service/pb/media \
		--go-grpc_opt=paths=source_relative

community-proto:
	@protoc \
		--proto_path=protobuf "protobuf/community.proto" \
		--go_out=./community-service/pb/community \
		--go_opt=paths=source_relative \
		--go-grpc_out=./community-service/pb/community \
		--go-grpc_opt=paths=source_relative
	@protoc \
		--proto_path=protobuf "protobuf/media.proto" \
		--go_out=./community-service/pb/media \
		--go_opt=paths=source_relative \
		--go-grpc_out=./community-service/pb/media \
		--go-grpc_opt=paths=source_relative

gateway:
	@protoc \
		--proto_path=protobuf "protobuf/auth.proto" \
		--go_out=./api-gateway/pb/auth \
		--go_opt=paths=source_relative \
		--go-grpc_out=./api-gateway/pb/auth \
		--go-grpc_opt=paths=source_relative
	@protoc \
		--proto_path=protobuf "protobuf/users.proto" \
		--go_out=./api-gateway/pb/user \
		--go_opt=paths=source_relative \
		--go-grpc_out=./api-gateway/pb/user \
		--go-grpc_opt=paths=source_relative
	@protoc \
		--proto_path=protobuf "protobuf/email.proto" \
		--go_out=./api-gateway/pb/email \
		--go_opt=paths=source_relative \
		--go-grpc_out=./api-gateway/pb/email \
		--go-grpc_opt=paths=source_relative
	@protoc \
		--proto_path=protobuf "protobuf/tweet.proto" \
		--go_out=./api-gateway/pb/tweet \
		--go_opt=paths=source_relative \
		--go-grpc_out=./api-gateway/pb/tweet \
		--go-grpc_opt=paths=source_relative
	@protoc \
		--proto_path=protobuf "protobuf/chat.proto" \
		--go_out=./api-gateway/pb/chat \
		--go_opt=paths=source_relative \
		--go-grpc_out=./api-gateway/pb/chat \
		--go-grpc_opt=paths=source_relative
	@protoc \
		--proto_path=protobuf "protobuf/community.proto" \
		--go_out=./api-gateway/pb/community \
		--go_opt=paths=source_relative \
		--go-grpc_out=./api-gateway/pb/community \
		--go-grpc_opt=paths=source_relative
	

all-proto: user-proto auth-proto gateway email-proto media-proto tweet-proto interaction-proto chat-proto community-proto

SERVICE_NAME = community-service

create-service:
	@mkdir $(SERVICE_NAME)\internal\app
	@copy nul $(SERVICE_NAME)\internal\app\main.go
	@mkdir $(SERVICE_NAME)\internal\application\controller
	@mkdir $(SERVICE_NAME)\internal\application\routes
	@mkdir $(SERVICE_NAME)\internal\database
	@copy nul $(SERVICE_NAME)\internal\database\db.go
	@copy nul $(SERVICE_NAME)\internal\database\migration.go
	@mkdir $(SERVICE_NAME)\internal\domain\entities
	@mkdir $(SERVICE_NAME)\internal\domain\services
	@mkdir $(SERVICE_NAME)\internal\errorhandler
	@mkdir $(SERVICE_NAME)\internal\infrastructure\config
	@mkdir $(SERVICE_NAME)\internal\infrastructure\middleware
	@mkdir $(SERVICE_NAME)\internal\infrastructure\repository
	@mkdir $(SERVICE_NAME)\pb
	@copy nul $(SERVICE_NAME)\Dockerfile
