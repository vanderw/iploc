package config

import (
	"github.com/spf13/viper"
	"github.com/vanderw/goskel/types/proto"
)

var (
	Config *AppConfig = nil
)

type Runtime struct {
	Provider string `toml:"provider"` // active ip/geo provider
}

type Jaeger struct {
	Host    string `toml:"host"`
	Port    int    `toml:"port"`
	Enabled bool   `toml:"enabled"`
}

type AppConfig struct {
	Log       *proto.Log      `toml:"log"`
	Http      *proto.EndPoint `toml:"http"`
	Providers []*proto.Api    `toml:"providers"`
	Storage   *proto.Service  `toml:"storage"`
	Jaeger    *Jaeger         `toml:"jaeger"`
	Runtime   *Runtime        `toml:"runtime"`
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
