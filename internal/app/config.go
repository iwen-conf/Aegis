package app

import "os"

const defaultHTTPAddr = ":8080"

type Config struct {
	HTTPAddr string
}

func LoadConfig() Config {
	addr := os.Getenv("AEGIS_HTTP_ADDR")
	if addr == "" {
		addr = defaultHTTPAddr
	}

	return Config{
		HTTPAddr: addr,
	}
}
