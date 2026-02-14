package serverconfig

import (
	"context"
	"jgcxtech.com/go-web-dev/internal/config"
	"math/rand"
	"os"
	"strings"
	"time"
)

// GetEnv looks up the given key from the environment, returning its value if
// it exists, and otherwise returning the given fallback value.
func GetEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

type configOverride struct {
	DBHost         string `yaml:"DBHost"`
	DBName         string `yaml:"DBName"`
	DBPassword     string `yaml:"DBPassword`
	RedisCacheHost string `yaml:"RedisCacheHost"`
	RedisCachePort string `yaml:"RedisCachePort"`
}

func Init(ctx context.Context) (_ *config.Config, err error) {

	cfg := &config.Config{
		DBHost:          chooseOne(GetEnv("GO_DISCOVERY_DATABASE_HOST", "localhost")),
		DBUser:          GetEnv("GO_DISCOVERY_DATABASE_USER", "mysql"),
		DBPassword:      os.Getenv("GO_DISCOVERT_DATABASE_PASSWORD"),
		DBSecondaryHost: chooseOne(os.Getenv("GO_DISCOVERY_DATABASE_SECONDARY_HOST")),
		DBPort:          GetEnv("GO_DISCOVERY_DATABASE_PORT", "3306"),
		DBName:          GetEnv("GO_DISCOVERY_DATABASE_NAME", "discovery-db"),
		RedisCacheHost:  GetEnv("GO_DISCOVERY_REDIS_HOST", "localhost"),
		RedisCachePort:  GetEnv("GO_DISCOVERY_REDIS_PORT", "6379"),
	}
	return cfg, nil

}



func chooseOne(configVar string) string {
	fields := strings.Fields(configVar)
	if len(fields) == 0 {
		return ""
	}
	src := rand.NewSource(time.Now().UnixNano())
	rng := rand.New(src)
	return fields[rng.Intn(len(fields))]
}
