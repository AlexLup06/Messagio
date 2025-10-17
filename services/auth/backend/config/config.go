package config

import "messaging-app/services/auth/backend/db"

// Contains all configurations of our backend by combining smaller configurations of other subsystems.
// Like DbConfiguration, later InfluxConfiguration etc.
type Config struct {
	DbConfig       db.Config
	DevMode        bool   `env:"DEV_MODE, default=true"`
	JWTKey         string `env:"JWT_KEY"`
	GoogleClientId string `evn:"GOOGLE_CLIENT_ID`
}
