# 创建rpc服务
goctl rpc protoc ./apps/im/rpc/im.proto --go_out=./apps/im/rpc --go-grpc_out=./apps/im/rpc --zrpc_out=./apps/im/rpc

# 创建api服务
goctl api go -api ./apps/im/api/im.api -dir ./apps/im/api -style=gozero

# 建立模型
goctl model mongo --type chatLog --dir ./apps/im/immodels
goctl model mongo --type conversations --dir ./apps/im/immodels
goctl model mongo --type conversation --dir ./apps/im/immodels