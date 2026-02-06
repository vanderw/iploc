package config

import (
	"github.com/spf13/viper"
	"github.com/vanderw/goskel/types/proto"
)

var (
	Config *AppConfig = nil
)

type AppConfig struct {
	Log       *proto.Log
	Http      *proto.EndPoint
	Providers []*proto.Api
	Storage   *proto.Service
}

func ReloadConfig(file string) (*AppConfig, error) {
	v := viper.New()
	v.AddConfigPath(".")
	v.SetConfigFile(file)
	err := v.ReadInConfig()
	if err != nil {
		return nil, err
	}

	err = v.Unmarshal(&Config)
	if err != nil {
		return nil, err
	}
	return Config, nil
}
