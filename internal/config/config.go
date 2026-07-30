package config

import (
	"log"
	"os"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Env         string `yaml:"env" env-required:"true"` //or "env-default:"..."" could be used
	StoragePath string `yaml:"storage_path" env-required:"true"`
	HttpServer  `yaml:"http_server"`
}

type HttpServer struct {
	Address     string        `yaml:"address" env-default:"localhost:8080"`
	Timeout     time.Duration `yaml:"timeout" env-default:"4s"`
	IdleTimeout time.Duration `yaml:"idle_timeout" env-default:"60s"`
	User        string        `yaml:"user" env-required:"true"`
	Password    string        `yaml:"password" env-required:"true" env:"HTTP_SERVER_PASSWORD"`
}

func MustLoad() *Config {
	config := os.Getenv("CONFIG_PATH")

	if config == "" {
		log.Fatal("CONFIG_PATH is not set")
	}

	if _, err := os.Stat(config); os.IsNotExist(err) {
		log.Fatalf("config file doesn't exist: %v", config)
	}

	var conf Config

	if err := cleanenv.ReadConfig(config, &conf); err != nil {
		log.Fatalf("cannot read config: %v", err)
	}

	return &conf
}
