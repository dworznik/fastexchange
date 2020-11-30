package server

import (
	"fmt"
	"github.com/kelseyhightower/envconfig"
	"log"
)

type Config struct {
	Server struct {
		Port string `envconfig:"SERVER_PORT"`
		Host string `envconfig:"SERVER_HOST"`
	}
	Database struct {
		Username string `envconfig:"DB_USERNAME"`
		Password string `envconfig:"DB_PASSWORD"`
		Host     string `envconfig:"DB_HOST"`
		Port     string `envconfig:"DB_PORT"`
	}
	Memcache struct {
		Host string `envconfig:"MEMCACHE_HOST"`
		Port string `envconfig:"MEMCACHE_PORT"`
	}
}

func (c *Config) MemcacheURL() string {
	return fmt.Sprintf("%s:%s", c.Memcache.Host, c.Memcache.Port)
}

func (c *Config) ServerAddress() string {
	return fmt.Sprintf("%s:%s", c.Server.Host, c.Server.Port)
}

func InitConfig(config *Config) {
	fmt.Println("Config process")
	err := envconfig.Process("", config)
	fmt.Println(config)
	if err != nil {
		log.Fatal(err)
	}

}
