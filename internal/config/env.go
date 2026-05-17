package config

import "os"

type Env struct {
	Port string
	Env  string
}

func Load() Env {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	env := os.Getenv("ENV")
	if env == "" {
		env = "local"
	}

	return Env{
		Port: port,
		Env:  env,
	}
}

func (e Env) IsLocal() bool {
	return e.Env == "local"
}
