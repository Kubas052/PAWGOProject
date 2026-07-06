package config

type Config struct {
	DBPath    string
	JWTSecret string
}

func Load() *Config {
	return &Config{
		DBPath:    "library.db",
		JWTSecret: "supersecretkey",
	}
}
