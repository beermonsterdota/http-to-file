package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"github.com/BurntSushi/toml"
)

type config struct {
	URL          string            `toml:"url"`
	File         string            `toml:"file"`
	PollInterval int64             `toml:"pollInterval"`
	Headers      map[string]string `toml:"headers"`
}

func main() {
	configPath := flag.String("config", "config.toml", "path to the TOML config file")
	flag.Parse()

	cfg, interval, err := loadConfig(*configPath)
	if err != nil {
		log.Fatal(err)
	}

	client := &http.Client{Timeout: 30 * time.Second}
	for {
		delay := interval
		if err := fetchToFile(client, cfg); err != nil {
			delay = interval * 10
			log.Printf("%v (retry in %s)", err, delay)
		}
		time.Sleep(delay)
	}
}

func loadConfig(path string) (config, time.Duration, error) {
	cfg := config{PollInterval: 1000}
	metadata, err := toml.DecodeFile(path, &cfg)
	if err != nil {
		return cfg, 0, fmt.Errorf("read config: %w", err)
	}
	if unknown := metadata.Undecoded(); len(unknown) > 0 {
		return cfg, 0, fmt.Errorf("config: unknown keys %q", unknown)
	}
	if cfg.PollInterval <= 0 || cfg.PollInterval > math.MaxInt64/int64(time.Millisecond)/10 {
		return cfg, 0, errors.New("config: pollInterval must be a positive number of milliseconds that fits the retry delay")
	}

	source, err := url.Parse(cfg.URL)
	if err != nil || source.Hostname() == "" || (source.Scheme != "http" && source.Scheme != "https") {
		return cfg, 0, errors.New("config: url must be an absolute HTTP or HTTPS URL")
	}
	if cfg.File == "" {
		return cfg, 0, errors.New("config: file is required")
	}
	if !filepath.IsAbs(cfg.File) {
		cfg.File = filepath.Join(filepath.Dir(path), cfg.File)
	}

	return cfg, time.Duration(cfg.PollInterval) * time.Millisecond, nil
}

func fetchToFile(client *http.Client, cfg config) error {
	req, err := http.NewRequest(http.MethodGet, cfg.URL, nil)
	if err != nil {
		return fmt.Errorf("create HTTP request: %w", err)
	}
	for name, value := range cfg.Headers {
		if http.CanonicalHeaderKey(name) == "Host" {
			req.Host = value
		} else {
			req.Header.Set(name, value)
		}
	}

	response, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("HTTP request: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return fmt.Errorf("HTTP request: %s", response.Status)
	}

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return fmt.Errorf("read HTTP response: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(cfg.File), 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}
	if err := os.WriteFile(cfg.File, body, 0o600); err != nil {
		return fmt.Errorf("write output file: %w", err)
	}
	return nil
}
