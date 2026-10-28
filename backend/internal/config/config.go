package config

import "os"

type Config struct {
	Addr        string
	DatabaseURL string
	JWTSecret   string
	UploadDir   string
	Seed        bool
}

func Load() Config {
	return Config{
		Addr:        get("ADDR", ":8080"),
		DatabaseURL: get("DATABASE_URL", "postgres://sportbook:sportbook@localhost:5432/sportbook?sslmode=disable"),
		JWTSecret:   get("JWT_SECRET", "dev-secret-change-me"),
		UploadDir:   get("UPLOAD_DIR", "./uploads"),
		Seed:        get("SEED", "true") == "true",
	}
}

func get(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
