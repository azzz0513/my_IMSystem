package main

import (
	"fmt"
	"time"

	"github.com/HYY-yu/sail-client"
)

type Config struct {
	Name string
	Host string
	Port string
	Mode string

	Database string

	UserRpc struct {
		Etcd struct {
			Host []string
			Key  string
		}
	}
	Redisx struct {
		Host string
		Pass string
	}
	JwtAuth struct {
		AccessSecret string
	}
}

func main() {
	var cfg Config
	s := sail.New(&sail.MetaConfig{
		ETCDEndpoints:  "8.138.230.142:3379",
		ProjectKey:     "98c6f2c2287f4c73cea3d40ae7ec3ff2",
		Namespace:      "user",
		Configs:        "user-api.yaml",
		ConfigFilePath: "./conf",
		LogLevel:       "DEBUG",
	}, sail.WithOnConfigChange(func(configFileKey string, s *sail.Sail) {
		if s.Err() != nil {
			fmt.Println(s.Err().Error())
			return
		}

		fmt.Println(s.Pull())

		v, err := s.MergeVipers()
		if err != nil {
			fmt.Println(err.Error())
			return
		}
		v.Unmarshal(&cfg)
		fmt.Println(cfg, "\n", cfg.Database)
	}))
	if s.Err() != nil {
		fmt.Println(s.Err().Error())
		return
	}

	fmt.Println(s.Pull())

	v, err := s.MergeVipers()
	if err != nil {
		fmt.Println(err.Error())
		return
	}
	v.Unmarshal(&cfg)
	fmt.Println(cfg, "\n", cfg.Database)

	for {
		time.Sleep(1 * time.Second)
	}
}
