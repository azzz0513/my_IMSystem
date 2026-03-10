# 构建RPC
goctl rpc protoc ./apps/user/rpc/user.proto --go_out=./apps/user/rpc/ --go-grpc_out=./apps/user/rpc/ --zrpc_out=./apps/user/rpc/

# 构建API
goctl api go -api ./apps/user/api/user.api -dir ./apps/user/api -style=gozero

# 构建Model
goctl model mysql ddl -src=./deploy/mysql/social.sql -dir=./apps/social/models -c