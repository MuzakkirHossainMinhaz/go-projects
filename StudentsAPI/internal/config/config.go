package config

import (
	"flag"
	"log"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

type HTTPServerConfig struct {
	Host string `yaml:"host" env:"HTTP_HOST" env-default:"localhost"`
	Port int    `yaml:"port" env:"HTTP_PORT" env-default:"8080"`
}

type Config struct {
	Env         string           `yaml:"env" env:"ENV" env-default:"prod" env-required:"true"`
	StoragePath string           `yaml:"storage_path" env:"STORAGE_PATH" env-default:"storage/storage.db" env-required:"true"`
	HTTPServer  HTTPServerConfig `yaml:"http_server"`
}

func MustLoadConfig() *Config {
	var configPath string
	configPath = os.Getenv("CONFIG_PATH")
	if configPath == "" {
		flags := flag.String("config", "config/local.yaml", "Path to the configuration file")
		flag.Parse()
		configPath = *flags

		if configPath == "" {
			log.Fatal("CONFIG_PATH environment variable is not set and no config file path provided")
		}
	}

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		log.Fatalf("Configuration file does not exist at path: %s", configPath)
	}

	var cfg Config
	err := cleanenv.ReadConfig(configPath, &cfg)
	if err != nil {
		log.Fatalf("Error reading configuration file: %v", err)
	}

	return &cfg
}
