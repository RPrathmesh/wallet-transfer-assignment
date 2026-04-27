package models

type Config struct {
	PgConfig struct {
		DBUser     string `yaml:"db_user"`
		DBPassword string `yaml:"db_password"`
		DBHost     string `yaml:"db_host"`
		DBPort     int    `yaml:"db_port"`
		DBName     string `yaml:"db_name"`
		SSLMode    string `yaml:"sslmode"`
	} `yaml:"pgConfig"`
}
