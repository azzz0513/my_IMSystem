package websocket

import (
	"fmt"
	"net/http"
	"time"
)

type Authentication interface {
	Auth(w http.ResponseWriter, req *http.Request) bool
	UserId(r *http.Request) string
}

type authentication struct{}

// Auth 认证请求，这里简单地返回true，表示所有请求都通过认证
func (*authentication) Auth(w http.ResponseWriter, req *http.Request) bool {
	return true
}

// UserId 从请求中提取用户ID，如果没有提供则生成一个基于当前时间的ID
func (*authentication) UserId(r *http.Request) string {
	query := r.URL.Query()
	if query != nil && query["userId"] != nil {
		return fmt.Sprintf("%v", query["userId"])
	}
	return fmt.Sprintf("%v", time.Now().UnixMilli())
}
