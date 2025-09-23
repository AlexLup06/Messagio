package config

type Config struct {
	DevMode bool   `env:"DEV_MODE, default=true"`
	JWTKey  string `env:"JWT_KEY"`
}
