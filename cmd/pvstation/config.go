package main

import "flag"

type Config struct {
	Addr string
	Data string
	Web  string
}

func ParseConfig() Config {
	cfg := Config{}
	flag.StringVar(&cfg.Addr, "addr", "127.0.0.1:8080", "listen address")
	flag.StringVar(&cfg.Data, "data", "./data", "file persistence root")
	flag.StringVar(&cfg.Web, "web", "./web/pages", "frontend pages directory")
	flag.Parse()
	return cfg
}
