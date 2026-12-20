package config

import (
	"fmt"

	"github.com/jinzhu/configor"
)

type Configs struct {
	Server     ServerConfig     `yaml:"server"`
	DB         DatabaseConfig   `yaml:"database"`
	CORS       CORSConfig       `yaml:"cors"`
	MinIO      MinIOConfig      `yaml:"minio"`
	OIDC       OIDCConfig       `yaml:"oidc"`
	Cloudflare CloudflareConfig `yaml:"cloudflare"`
}

type ServerConfig struct {
	Port int `yaml:"port" default:"8080"`
	// Timezone is the zone dates are displayed in, e.g. Asia/Shanghai. Empty
	// means UTC, so the host's clock never shifts what a reader sees.
	Timezone string `yaml:"timezone" default:"Asia/Shanghai"`
}

type DatabaseConfig struct {
	Host     string `yaml:"host" default:"localhost"`
	Port     int    `yaml:"port" default:"5432"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	Name     string `yaml:"name"`
}

type CORSConfig struct {
	AllowedOrigins []string `yaml:"allowed_origins"`
}

type MinIOConfig struct {
	Endpoint  string `yaml:"endpoint"`
	Bucket    string `yaml:"bucket"`
	AccessKey string `yaml:"access_key"`
	SecretKey string `yaml:"secret_key"`
	Region    string `yaml:"region"`
	Secure    bool   `yaml:"secure"`
}

type OIDCConfig struct {
	Issuer   string `yaml:"issuer" default:"https://auth.arorms.cn/realms/arorms"`
	Audience string `yaml:"audience" default:"blog-backend"`
}

type CloudflareConfig struct {
	ZoneID   string `yaml:"zone_id"`
	APIToken string `yaml:"api_token"`
	Host     string `yaml:"host" default:"blog.arorms.cn"`
}

func Load(path string) (Configs, error) {
	var cfg Configs
	if err := configor.Load(&cfg, path); err != nil {
		return Configs{}, fmt.Errorf("load config %s: %w", path, err)
	}
	return cfg, nil
}
