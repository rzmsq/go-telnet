package parser

import (
	"errors"
	"flag"
	"go-telnet/internal/config"
	"strconv"
	"time"
)

var (
	ErrArgs        = errors.New("not enough or too many arguments")
	ErrInvalidPort = errors.New("port must be between 1 and 65535")
	ErrInvalidHost = errors.New("invalid host")
)

func ParseCommandLine() (*config.Config, error) {
	var timeoutSec int
	flag.IntVar(&timeoutSec, "timeout", 10, "timeout in seconds")
	flag.Parse()

	if flag.NArg() != 2 {
		return nil, ErrArgs
	}

	host, port := flag.Arg(0), flag.Arg(1)
	err := validateHostAndPort(host, port)
	if err != nil {
		return nil, err
	}

	return &config.Config{
		Duration: time.Duration(timeoutSec) * time.Second,
		Host:     host,
		Port:     port,
	}, nil
}

func validateHostAndPort(host, port string) error {
	p, err := strconv.Atoi(port)
	if err != nil || p < 1 || p > 65535 {
		return ErrInvalidPort
	}
	if host == "" {
		return ErrInvalidHost
	}
	return nil
}
