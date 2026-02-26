
gen:
	protoc --go_out=./internal/grpc/pb/ --go_opt=paths=source_relative --go-grpc_out=./internal/grpc/pb/ --go-grpc_opt=paths=source_relative proto/user/user.proto && echo "created user proto files" \
	&& protoc --go_out=./internal/grpc/pb/ --go_opt=paths=source_relative --go-grpc_out=./internal/grpc/pb/ --go-grpc_opt=paths=source_relative proto/token/token.proto && echo "created token proto files"