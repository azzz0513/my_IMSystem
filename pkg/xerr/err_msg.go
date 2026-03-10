package xerr

var codeMsg = map[int]string{
	SERVER_COMMON_ERROR: "服务端异常，请稍后再试",
	REQUEST_PARAM_ERROR: "请求参数错误",
	DB_ERROR:            "数据库异常，请稍后再试",
}

// ErrMsg 根据错误码获取错误信息
func ErrMsg(code int) string {
	if msg, ok := codeMsg[code]; ok {
		return msg
	}
	return codeMsg[SERVER_COMMON_ERROR]
}
