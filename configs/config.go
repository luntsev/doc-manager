package configs

import (
	"errors"
	"github.com/joho/godotenv"
	"github.com/rs/zerolog"
	"log"
	"os"
	"regexp"
)

type Config struct {
	Storage ConfRustFS
	Logger  ConfZerolog
}

type ConfRustFS struct {
	Url       string
	AccessKey string
	SecretKey string
	Timeout   string
}

type ConfZerolog struct {
	LogLevel  zerolog.Level
	LogFormat string
}

func LoadConfig(envFile string) *Config {
	err := godotenv.Load(envFile)
	if err != nil {
		log.Printf("Error loading .env file: %s. Using default config.", err.Error())
	}

	var storageConf ConfRustFS

	storageConf.Url = getEnvValue("RUSTFS_URL", "localhost", nil)
	storageConf.AccessKey = getEnvValue("RUSTFS_ACCESS_KEY", "doc-manager", nil)
	storageConf.SecretKey = getEnvValue("RUSTFS_SECRET_KEY", "doc-manager", nil)

	var durationRegex = regexp.MustCompile(`^((\d+(\.\d+)?)(ns|us|µs|ms|s|m|h))+$`)
	storageConf.Timeout = getEnvValue("RUSTFS_TIMEOUT", "5s", func(value string) error {
		if !durationRegex.MatchString(value) {
			return errors.New("wrong value in variable RUSTFS_TIMEOUT, use 5s timeout")
		}
		return nil
	})

	var logConf ConfZerolog

	logLevelStr := getEnvValue("LOG_LEVEL", "warning", func(value string) error {
		if value != "trace" && value != "debug" && value != "info" && value != "warning" && value != "error" && value != "fatal" && value != "panic" {
			return errors.New("wrong value in variable LOG_LEVEL")
		}
		return nil
	})

	switch logLevelStr {
	case "trace":
		logConf.LogLevel = zerolog.TraceLevel
	case "debug":
		logConf.LogLevel = zerolog.DebugLevel
	case "info":
		logConf.LogLevel = zerolog.InfoLevel
	case "warning":
		logConf.LogLevel = zerolog.WarnLevel
	case "error":
		logConf.LogLevel = zerolog.ErrorLevel
	case "fatal":
		logConf.LogLevel = zerolog.FatalLevel
	case "panic":
		logConf.LogLevel = zerolog.PanicLevel
	default:
		logConf.LogLevel = zerolog.NoLevel
	}

	logConf.LogFormat = getEnvValue("LOG_FORMAT", "console", func(value string) error {
		if value != "json" && value != "console" {
			return errors.New("wrong value in variable LOG_FORMAT")
		}
		return nil
	})

	return &Config{
		Storage: storageConf,
		Logger:  logConf,
	}
}

func getEnvValue(envKey, defaultValue string, fn func(value string) error) string {
	value := os.Getenv(envKey)
	if value == "" {
		log.Printf("Unable load variable %s, using default value: %s", envKey, defaultValue)
		return defaultValue
	}

	if fn != nil {
		if err := fn(value); err != nil {
			log.Printf("Wrong value in envirenment variable %s, using default value: %s", envKey, defaultValue)
			return defaultValue
		}
	}

	return value
}
