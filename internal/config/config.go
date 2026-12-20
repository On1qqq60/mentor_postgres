package cfg

import (
	"errors"
	"fmt"
	"os"
	"reflect"

	"github.com/joho/godotenv"
	"gopkg.in/yaml.v3"
)

type Config struct {
	HTTPPort         string
	HTTPUser         string
	HTTPPassword     string
	PostgresUser     string
	PostgresPassword string
	PostgresDB       string
	PostgresHost     string
	PostgresPort     string
}

type fileConfig struct {
	HTTPPort         string `yaml:"http_port"`
	HTTPUser         string `yaml:"http_user"`
	HTTPPassword     string `yaml:"http_password"`
	PostgresUser     string `yaml:"postgres_user"`
	PostgresPassword string `yaml:"postgres_password"`
	PostgresDB       string `yaml:"postgres_db"`
	PostgresHost     string `yaml:"postgres_host"`
	PostgresPort     string `yaml:"postgres_port"`
}

func NewConfig() (Config, error) {
	if err := loadEnv(); err != nil {
		return Config{}, err
	}

	fileCfg, err := loadYAML()
	if err != nil {
		return Config{}, err
	}

	cfg := Config{
		HTTPPort:         firstNonEmpty(os.Getenv("HTTP_PORT"), fileCfg.HTTPPort),
		HTTPUser:         firstNonEmpty(os.Getenv("HTTP_USER"), fileCfg.HTTPUser),
		HTTPPassword:     firstNonEmpty(os.Getenv("HTTP_PASSWORD"), fileCfg.HTTPPassword),
		PostgresUser:     firstNonEmpty(os.Getenv("POSTGRES_USER"), fileCfg.PostgresUser),
		PostgresPassword: firstNonEmpty(os.Getenv("POSTGRES_PASSWORD"), fileCfg.PostgresPassword),
		PostgresDB:       firstNonEmpty(os.Getenv("POSTGRES_DB"), fileCfg.PostgresDB),
		PostgresHost:     firstNonEmpty(os.Getenv("POSTGRES_HOST"), fileCfg.PostgresHost),
		PostgresPort:     firstNonEmpty(os.Getenv("POSTGRES_PORT"), fileCfg.PostgresPort),
	}

	v := reflect.ValueOf(&cfg).Elem()
	for i := 0; i < v.NumField(); i++ {
		field := v.Field(i)
		if field.Kind() == reflect.String && field.String() == "" {
			return Config{}, fmt.Errorf("empty field: %s", v.Type().Field(i).Name)
		}
	}

	return cfg, nil
}

func loadEnv() error {
	for _, path := range []string{".env", "../../.env"} {
		err := godotenv.Load(path)
		if err == nil {
			return nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}

	return nil
}

func loadYAML() (fileConfig, error) {
	var cfg fileConfig
	for _, path := range []string{"config/local.yaml", "../../config/local.yaml"} {
		data, err := os.ReadFile(path)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			return fileConfig{}, err
		}
		if err := yaml.Unmarshal(data, &cfg); err != nil {
			return fileConfig{}, err
		}
		return cfg, nil
	}

	return fileConfig{}, fmt.Errorf("config/local.yaml not found")
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
