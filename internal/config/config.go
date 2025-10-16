package config

import "time"

type Config struct {
	Duration time.Duration
	Host     string
	Port     string
}
