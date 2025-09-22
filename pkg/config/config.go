// pkg/config/config.go
package config

import (
	"time"
)

type Config struct {
	Region   string              `yaml:"region"`
	NodeID   string              `yaml:"node_id"`
	Database DatabaseConfig      `yaml:"database"`
	NATS     NATSConfig          `yaml:"nats"`
	QUIC     QUICConfig          `yaml:"quic"`
	Repl     ReplicationConfig   `yaml:"replication"`
}

type DatabaseConfig struct {
	Driver   string `yaml:"driver"`   // postgres, mysql
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Database string `yaml:"database"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	SSLMode  string `yaml:"ssl_mode"`
}

type NATSConfig struct {
	URLs     []string `yaml:"urls"`
	Subject  string   `yaml:"subject_prefix"`
	Username string   `yaml:"username"`
	Password string   `yaml:"password"`
	Token    string   `yaml:"token"`
}

type QUICConfig struct {
	ListenAddr      string        `yaml:"listen_addr"`
	CertFile        string        `yaml:"cert_file"`
	KeyFile         string        `yaml:"key_file"`
	MaxStreamCount  int           `yaml:"max_stream_count"`
	KeepAlive       time.Duration `yaml:"keep_alive"`
	HandshakeTimeout time.Duration `yaml:"handshake_timeout"`
}

type ReplicationConfig struct {
	Mode            string        `yaml:"mode"`  // primary, secondary, multi-master
	BatchSize       int           `yaml:"batch_size"`
	BatchTimeout    time.Duration `yaml:"batch_timeout"`
	ConflictPolicy  string        `yaml:"conflict_policy"`  // lww, manual, custom
	HealthInterval  time.Duration `yaml:"health_interval"`
	Tables          []string      `yaml:"tables"`  // tables to replicate
}