package main

import (
	"bufio"
	"errors"
	"fmt"
	"go-telnet/internal/parser"
	"io"
	"log"
	"net"
	"os"
	"strings"
	"sync"
)

func main() {
	if err := runApp(); err != nil {
		if err == io.EOF {
			fmt.Println("Connection closed by remote host")
		}
		_, errStdErr := fmt.Fprintln(os.Stderr, "ERROR:", err)
		if errStdErr != nil {
			panic(err)
		}
		if errors.Is(err, parser.ErrArgs) || errors.Is(err, parser.ErrInvalidPort) || errors.Is(err, parser.ErrInvalidHost) {
			_, err = fmt.Fprintln(os.Stdout, "Usage: go-telnet [-timeout sec] HOST PORT")
			if err != nil {
				return
			}
		}
		os.Exit(1)
	}
}

func runApp() error {

	cfg, err := parser.ParseCommandLine()
	if err != nil {
		return err
	}

	conn, err := net.DialTimeout("tcp", net.JoinHostPort(cfg.Host, cfg.Port), cfg.Duration)
	if err != nil {
		return err
	}
	defer func(conn net.Conn) {
		err = conn.Close()
		if err != nil {
			log.Println(err)
		}
	}(conn)

	errChan := make(chan error, 2)

	wg := sync.WaitGroup{}
	wg.Go(func() {
		errChan <- wrapper(os.Stdin, func(line string) {
			_, err = conn.Write([]byte(line + "\n"))
			if err != nil {
				log.Println(err)
				return
			}
		})
	})

	wg.Go(func() {
		errChan <- wrapper(conn, func(line string) {
			_, err = io.Copy(os.Stdout, strings.NewReader(line+"\n"))
			if err != nil {
				log.Println(err)
				return
			}
		})
	})

	err = <-errChan
	if err != nil {
		return err
	}

	return nil
}

func wrapper(r io.Reader, fn func(line string)) error {
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()
		fn(line)
	}
	err := scanner.Err()
	if err != nil {
		return err
	}
	return nil
}
