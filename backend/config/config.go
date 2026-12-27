package config

import "os"

type Config struct {
	Address          string
	DatabaseURL      string
	SupabaseURL      string
	SupabaseSecretKey string
}

func Load() Config {
	address := os.Getenv("APP_ADDRESS")
	if address == "" {
		address = ":8080"
	}

	return Config{
		Address:           address,
		DatabaseURL:       os.Getenv("DATABASE_URL"),
		SupabaseURL:       os.Getenv("SUPABASE_URL"),
		SupabaseSecretKey: os.Getenv("SUPABASE_SECRET_KEY"),
	}
}