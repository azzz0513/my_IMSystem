package rpc_server

import (
	"context"

	"github.com/pkg/errors"
	"github.com/zeromicro/go-zero/core/logx"
	zerr "github.com/zeromicro/x/errors"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func LogInterceptor(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
	// 完成业务
	resp, err = handler(ctx, req)
	if err == nil {
		return resp, nil
	}

	// 错误处理
	logx.WithContext(ctx).Errorf("【RPC SRV ERR】 %v", err)

	// 根据不同类型进行处理
	// 错误产生的原因
	causeErr := errors.Cause(err)
	if e, ok := causeErr.(*zerr.CodeMsg); ok {
		err = status.Error(codes.Code(e.Code), e.Msg)
	}

	return resp, err
}
