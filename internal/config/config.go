package config

type Config struct {
	Paths  Paths
	SQLite SQLiteConfig
}

type SQLiteConfig struct {
	MaxOpenConns int
	MaxIdleConns int
}

func NewDefault() *Config {
	return &Config{
		Paths: NewPaths(),
		SQLite: SQLiteConfig{
			MaxOpenConns: 1,
			MaxIdleConns: 1,
		},
	}
}
