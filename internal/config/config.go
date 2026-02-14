package config

type Config struct {
	DBHost, DBUser, DBPort, DBName string
	DBSecondaryHost                string
	DBPassword                     string `json:"-" yaml:"-"`

	// Configuration for redis page cache.
	RedisCacheHost, RedisCachePort string
}
