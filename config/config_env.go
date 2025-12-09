package config

import (
	"log"

	"github.com/ilyakaznacheev/cleanenv"
)

// configure environment variables
type Config struct {
	PORT              string `env:"PORT" env-default:"8080" env-required:"true"`
	ENVIRONMENT       string `env:"ENVIRONMENT" env-default:"development"`
	CONNECTION_STRING string `env:"CONNECTION_STRING" env-required:"true"`
}

// env definition
var Envs Config

// load env by condition
func LoadEnv() Config {
	err := cleanenv.ReadEnv(&Envs)

	if err != nil {
		log.Fatal("Failed to read env: ", err)
	}
	return Envs
}

// Get envs after loading
func GetEnv() Config {
	return Envs
}
