package config

import "os"

type Config struct {
	DBUrl     string
	LLMApiKey string
}

func Load() *Config {
	return &Config{
		DBUrl:     os.Getenv("DATABASE_URL"),
		LLMApiKey: os.Getenv("OPENAI_API_KEY"),
	}
}
