package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	HTTP     HTTPConfig     `yaml:"http"`
	Database DatabaseConfig `yaml:"database"`
	IMAP     IMAPConfig     `yaml:"imap"`
}

type HTTPConfig struct {
	Address string `yaml:"address"`
}

type DatabaseConfig struct {
	Driver string `yaml:"driver"`
	DSN    string `yaml:"dsn"`
}

type IMAPConfig struct {
	Host          string `yaml:"host"`
	Port          int    `yaml:"port"`
	UseTLS        bool   `yaml:"use_tls"`
	Username      string `yaml:"username"`
	Password      string `yaml:"password"`
	Mailbox       string `yaml:"mailbox"`
	PollSeconds   int    `yaml:"poll_seconds"`
	DefaultTarget string `yaml:"default_target"`
}

func Load(path string) (*Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(b, &cfg); err != nil {
		return nil, fmt.Errorf("parse yaml config: %w", err)
	}

	if cfg.HTTP.Address == "" {
		cfg.HTTP.Address = ":8080"
	}
	if cfg.Database.Driver == "" {
		cfg.Database.Driver = "sqlite"
	}
	if cfg.Database.DSN == "" {
		cfg.Database.DSN = "data/otp.db"
	}
	if cfg.IMAP.Mailbox == "" {
		cfg.IMAP.Mailbox = "INBOX"
	}
	if cfg.IMAP.PollSeconds <= 0 {
		cfg.IMAP.PollSeconds = 15
	}
	if cfg.IMAP.Port == 0 {
		if cfg.IMAP.UseTLS {
			cfg.IMAP.Port = 993
		} else {
			cfg.IMAP.Port = 143
		}
	}

	return &cfg, nil
}
