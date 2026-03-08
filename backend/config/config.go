package config

import "github.com/kelseyhightower/envconfig"

const production = "prod"

type Envs struct {
	ApiPort   string `envconfig:"API_PORT" required:"true"`
	DBPort    string `envconfig:"DB_PORT" required:"true"`
	DBHost    string `envconfig:"DB_HOST" required:"true"`
	DBUser    string `envconfig:"DB_USER" required:"true"`
	DBPass    string `envconfig:"DB_PASS" required:"true"`
	DBName    string `envconfig:"DB_NAME" required:"true"`
	DBPoolMin int    `envconfig:"DB_POOL_MIN_CONNS" required:"true"`
	DBPoolMax int    `envconfig:"DB_POOL_MAX_CONNS" required:"true"`
	JwtSecret string `envconfig:"JWT_SECRET" required:"true"`
	JwtExpiry string `envconfig:"JWT_EXPIRY" required:"false" default:"24h"`
	StaticDir string `envconfig:"PATH_STATIC" required:"true"`
	AvatarDir string `envconfig:"PATH_AVATARS" required:"true"`
	LogLvl    string `envconfig:"LOG_LEVEL" required:"true"`
}

func LoadEnvs() (*Envs, error) {
	var envs Envs
	if err := envconfig.Process("", &envs); err != nil {
		return nil, err
	}
	return &envs, nil
}

func (e *Envs) IsProd() bool { return e.LogLvl == production }
