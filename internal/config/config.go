package config

const DefaultBaseURL = "http://localhost:8080"

type Config struct {
	BaseURL string
}

func Load() *Config {
	return &Config{
		BaseURL: DefaultBaseURL,
	}
}
