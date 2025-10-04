package config

import (
	"log"

	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig    `mapstructure:"server"`
	Services []ServiceConfig `mapstructure:"services"`
}

type ServerConfig struct {
	Port string `mapstructure:"port"`
}

type ServiceConfig struct {
	Name        string `mapstructure:"name"`
	RoutePrefix string `mapstructure:"route_prefix"`
}

func LoadConfig() *Config {
	viper.AddConfigPath("./config")
	viper.SetConfigName("config")
	viper.SetConfigType("yml")

	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("Error reading config file, %s", err)
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		log.Fatalf("Unable to decode into struct, %v", err)
	}

	return &config
}