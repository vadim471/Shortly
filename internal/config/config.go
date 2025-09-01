package config

import (
	"github.com/spf13/viper"
	"log"
)

// Config хранит всю конфигурацию приложения.
// Структура соответствует YAML-файлу.
type Config struct {
	HTTP HTTPConfig
	Log  LogConfig
	//Postgres PostgresConfig
}

type HTTPConfig struct {
	Port string `mapstructure:"port"`
}

type LogConfig struct {
	Level string `mapstructure:"level"`
}

type PostgresConfig struct {
	URL string `mapstructure:"url"`
}

// New загружает конфигурацию из файла и переменных окружения.
func New() *Config {
	cfg := &Config{}

	// Указываем viper, где искать конфиг
	viper.AddConfigPath("./configs") // Путь относительно корня проекта
	viper.SetConfigName("config")    // Имя файла без расширения
	viper.SetConfigType("yaml")

	// Попытка прочитать файл
	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("Ошибка чтения файла конфигурации: %s", err)
	}

	// Попытка распарсить конфиг в нашу структуру
	if err := viper.Unmarshal(cfg); err != nil {
		log.Fatalf("Не удалось распарсить конфигурацию: %s", err)
	}

	return cfg
}
