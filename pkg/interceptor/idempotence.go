package interceptor

import (
	"context"
	"fmt"
	"my_IMSystem/pkg/xerr"

	"github.com/pkg/errors"
	"github.com/zeromicro/go-zero/core/collection"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/core/utils"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
)

type Idempotent interface {
	// 获取请求的标识
	Identify(ctx context.Context, method string) string

	// 是否支持幂等性
	IsIdempotentMethod(fullMethod string) bool

	// 幂等性的验证
	TryAcquire(ctx context.Context, id string) (resp interface{}, isAcquired bool)

	// 执行之后结果的保存
	SaveResp(ctx context.Context, id string, resp interface{}, respErr error) error
}

var (
	// 请求任务标识
	TKey = "my-imsystem-idempotent-task-id"

	// 设置rpc调度中rpc请求的标识
	DKey = "my-imsystem-idempotent-dispatch-key"
)

func ContextWithVal(ctx context.Context) context.Context {
	// 设置请求id
	return context.WithValue(ctx, TKey, utils.NewUuid())
}

// NewIdempotenceClient 客户端的拦截器
func NewIdempotenceClient(idempotent Idempotent) grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		// 获取唯一的key
		identify := idempotent.Identify(ctx, method)
		// 在rpc请求中的头部信息
		ctx = metadata.NewOutgoingContext(ctx, map[string][]string{
			DKey: {identify},
		})

		// 请求
		return invoker(ctx, method, req, reply, cc, opts...)
	}
}

// NewIdempotenceServer 服务器端的拦截器
func NewIdempotenceServer(idempotent Idempotent) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		// 获取请求的id
		identify := metadata.ValueFromIncomingContext(ctx, DKey)
		// 非幂等性方法或没有请求标识，直接处理
		if len(identify) == 0 || !idempotent.IsIdempotentMethod(info.FullMethod) {
			return handler(ctx, req)
		}
		fmt.Println("------ 请求进入幂等性处理 ------", identify)
		// 幂等性请求，尝试获取执行权限
		r, isAcquire := idempotent.TryAcquire(ctx, identify[0])
		if isAcquire {
			// 获取到执行权限，执行业务并缓存结果
			resp, err = handler(ctx, req)
			fmt.Println("------ 执行任务 ------", identify[0])

			if err := idempotent.SaveResp(ctx, identify[0], resp, err); err != nil {
				return resp, err
			}
			return resp, err
		}

		// 任务已经在执行或执行完成
		fmt.Println("------ 任务在执行 ------", identify)
		if r != nil {
			fmt.Println("------ 任务已经执行完了 ------", identify)
			return r, nil
		}

		// 可能还在执行
		return nil, errors.WithStack(xerr.New(int(codes.DeadlineExceeded), fmt.Sprintf("存在其他任务在执行")))
	}
}

var (
	DefaultIdempotent       = new(defaultIdempotent)
	DefaultIdempotentClient = NewIdempotenceClient(DefaultIdempotent)
)

type defaultIdempotent struct {
	// 获取和设置请求的id
	*redis.Redis
	// 存储
	*collection.Cache
	// 设置方法对幂等性的支持
	method map[string]bool
}

func NewDefaultIdempotent(c redis.RedisConf) Idempotent {
	cache, err := collection.NewCache(60 * 60)
	if err != nil {
		panic(err)
	}

	return &defaultIdempotent{
		Redis: redis.MustNewRedis(c),
		Cache: cache,
		method: map[string]bool{
			"/social.social/GroupCreate": true,
		},
	}
}

// Identify 获取请求的唯一标识
func (d *defaultIdempotent) Identify(ctx context.Context, method string) string {
	id := ctx.Value(TKey)
	// 让其生成请求id
	rpcId := fmt.Sprintf("%v.%s", id, method)
	return rpcId
}

// IsIdempotentMethod 是否支持幂等性
func (d *defaultIdempotent) IsIdempotentMethod(fullMethod string) bool {
	return d.method[fullMethod]
}

// TryAcquire 尝试获取执行权限
func (d *defaultIdempotent) TryAcquire(ctx context.Context, id string) (resp interface{}, isAcquired bool) {
	// 基于redis实现
	retry, err := d.SetnxEx(id, "1", 60*60)
	if err != nil {
		// 设置失败
		return nil, false
	}

	if retry {
		// 成功设置，表示可以执行
		return nil, true
	}

	resp, _ = d.Cache.Get(id)
	return resp, false
}

// SaveResp 保存执行结果
func (d *defaultIdempotent) SaveResp(ctx context.Context, id string, resp interface{}, respErr error) error {
	d.Cache.Set(id, resp)
	return nil
}
