package result

import (
	"context"
	"my_IMSystem/pkg/xerr"
	"net/http"

	"github.com/pkg/errors"
	"github.com/zeromicro/go-zero/core/logx"
	zrpcErr "github.com/zeromicro/x/errors"
	"google.golang.org/grpc/status"
)

type Response struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data"`
}

// Success 业务处理成功
func Success(data interface{}) *Response {
	return &Response{
		Code: 200,
		Msg:  "业务处理成功",
		Data: data,
	}
}

// Fail 业务处理失败
func Fail(code int, err string) *Response {
	return &Response{
		Code: code,
		Msg:  err,
		Data: nil,
	}
}

func OkHandler(_ context.Context, v interface{}) any {
	return Success(v)
}

func ErrHandler(name string) func(ctx context.Context, err error) (int, any) {
	return func(ctx context.Context, err error) (int, any) {
		// 设置默认错误码和错误信息
		errcode := xerr.SERVER_COMMON_ERROR
		errmsg := xerr.ErrMsg(errcode)

		// 提取具体的错误码和错误信息
		causeErr := errors.Cause(err)
		// 优先处理自定义错误类型
		if e, ok := causeErr.(*zrpcErr.CodeMsg); ok {
			errcode = e.Code
			errmsg = e.Msg
		} else {
			// 如果不是业务自定义错误，则尝试从 gRPC 错误中提取
			if gstatus, ok := status.FromError(causeErr); ok {
				// 如果是gRPC错误，则提取错误码和错误信息
				grpcCode := int(gstatus.Code())
				if msg := xerr.ErrMsg(grpcCode); msg != "" {
					// 如果能从错误码中找到对应的错误信息，则使用它
					errcode = grpcCode
					errmsg = msg
				}
			}
		}

		// 日志记录
		logx.WithContext(ctx).Errorf("【%s】 err %v", name, err)

		return http.StatusBadRequest, Fail(errcode, errmsg)
	}

}
