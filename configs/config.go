package configs

import (
	"errors"
	"github.com/joho/godotenv"
	"github.com/rs/zerolog"
	"log"
	"os"
	"regexp"
	"strconv"
)

type Config struct {
	Storage S3Conf
	Logger  ZerologConf
}

type S3Conf struct {
	Endpoint  string
	AccessKey string
	SecretKey string
	Region    string
	UseSSL    bool
	PathStyle bool
	Timeout   string
}

type ZerologConf struct {
	LogLevel  zerolog.Level
	LogFormat string
}

func LoadConfig(envFile string) *Config {
	err := godotenv.Load(envFile)
	if err != nil {
		log.Printf("Error loading .env file: %s. Using default config.", err.Error())
	}

	var s3Conf S3Conf

	s3Conf.Endpoint = getEnvValue("S3_ENDPOINT", "localhost", nil)
	s3Conf.AccessKey = getEnvValue("S3_ACCESS_KEY", "doc-manager", nil)
	s3Conf.SecretKey = getEnvValue("S3_SECRET_KEY", "doc-manager", nil)
	s3Conf.SecretKey = getEnvValue("S3_REGION", "local", nil)

	useSSL, err := strconv.ParseBool(getEnvValue("S3_USE_SSL", "false", nil))
	if err != nil {
		useSSL = false
		log.Printf("wrong value in variable S3_USE_SSL: %s", err.Error())
	}
	s3Conf.UseSSL = useSSL

	pathStyle, err := strconv.ParseBool(getEnvValue("S3_PATH_STYLE", "true", nil))
	if err != nil {
		pathStyle = true
		log.Printf("wrong value in variable S3_PATH_STYLE: %s", err.Error())
	}
	s3Conf.PathStyle = pathStyle

	var durationRegex = regexp.MustCompile(`^((\d+(\.\d+)?)(ns|us|µs|ms|s|m|h))+$`)
	s3Conf.Timeout = getEnvValue("RUSTFS_TIMEOUT", "5s", func(value string) error {
		if !durationRegex.MatchString(value) {
			return errors.New("wrong value in variable RUSTFS_TIMEOUT, use 5s timeout")
		}
		return nil
	})

	var zerologConf ZerologConf

	logLevelStr := getEnvValue("LOG_LEVEL", "warning", func(value string) error {
		if value != "trace" && value != "debug" && value != "info" && value != "warning" && value != "error" && value != "fatal" && value != "panic" {
			return errors.New("wrong value in variable LOG_LEVEL")
		}
		return nil
	})

	switch logLevelStr {
	case "trace":
		zerologConf.LogLevel = zerolog.TraceLevel
	case "debug":
		zerologConf.LogLevel = zerolog.DebugLevel
	case "info":
		zerologConf.LogLevel = zerolog.InfoLevel
	case "warning":
		zerologConf.LogLevel = zerolog.WarnLevel
	case "error":
		zerologConf.LogLevel = zerolog.ErrorLevel
	case "fatal":
		zerologConf.LogLevel = zerolog.FatalLevel
	case "panic":
		zerologConf.LogLevel = zerolog.PanicLevel
	default:
		zerologConf.LogLevel = zerolog.NoLevel
	}

	zerologConf.LogFormat = getEnvValue("LOG_FORMAT", "console", func(value string) error {
		if value != "json" && value != "console" {
			return errors.New("wrong value in variable LOG_FORMAT")
		}
		return nil
	})

	return &Config{
		Storage: s3Conf,
		Logger:  zerologConf,
	}
}

func getEnvValue(envKey, defaultValue string, fn func(value string) error) string {
	value := os.Getenv(envKey)
	if value == "" {
		log.Printf("unable load variable %s, using default value: %s", envKey, defaultValue)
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
