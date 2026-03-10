package configserver

import (
	"errors"

	"github.com/zeromicro/go-zero/core/conf"
)

var ErrNotSetConfig = errors.New("未设置配置信息")

type OnChange func([]byte) error

type ConfigServer interface {
	Build() error
	SetOnChange(OnChange)
	FromJsonBytes() ([]byte, error)
	// Error() error
}

type configServer struct {
	ConfigServer
	configFile string
}

func NewConfigServer(configFile string, s ConfigServer) *configServer {
	return &configServer{
		ConfigServer: s,
		configFile:   configFile,
	}
}

func (s *configServer) MustLoad(v any, change OnChange) error {
	//if s.ConfigServer.Error() != nil {
	//	return s.Error()
	//}

	if s.configFile == "" && s.ConfigServer == nil {
		return ErrNotSetConfig
	}

	if s.ConfigServer == nil {
		// 使用go-zero的默认方式
		conf.MustLoad(s.configFile, v)
		return nil
	}

	if change != nil {
		// 设置在配置变更时的回调函数
		s.SetOnChange(change)
	}

	if err := s.ConfigServer.Build(); err != nil {
		// 构建配置中心
		return err
	}

	data, err := s.ConfigServer.FromJsonBytes()
	if err != nil {
		return err
	}
	return LoadFromJsonBytes(data, v)
}

func LoadFromJsonBytes(data []byte, v any) error {
	return conf.LoadFromJsonBytes(data, v)
}

//func (s *configServer) Error() error {
//	return s.ConfigServer.Error()
//}
