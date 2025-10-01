package logger

import (
	"console-central/internal/config"
	"os"
	"time"

	"github.com/rs/zerolog"
)

type Logger interface {
	Debug(msg string)
	Info(msg string)
	Warn(msg string)
	Error(msg string)
	Fatal(msg string)
	WithContext(requestID string) Logger
	WithField(key string, value interface{}) Logger
	WithFields(fields map[string]interface{}) Logger
}

type Zerologger struct {
	logger zerolog.Logger
}

func NewZerologger(cfg *config.Config) (Logger, error) {
	var logger zerolog.Logger

	zerolog.TimeFieldFormat = time.RFC3339

	if cfg.Server.Environment == "development" {
		output := zerolog.ConsoleWriter{
			Out:        os.Stderr,
			TimeFormat: time.RFC3339,
		}
		logger = zerolog.New(output).With().Timestamp().Logger()
	} else {
		logger = zerolog.New(os.Stderr).With().Timestamp().Logger()
	}

	var level zerolog.Level

	switch cfg.Logging.Level {
	case "debug":
		level = zerolog.DebugLevel
	case "info":
		level = zerolog.InfoLevel
	case "warn":
		level = zerolog.WarnLevel
	case "error":
		level = zerolog.ErrorLevel
	case "fatal":
		level = zerolog.FatalLevel
	default:
		level = zerolog.InfoLevel
	}

	logger = logger.Level(level)

	return &Zerologger{logger: logger}, nil
}

func (z *Zerologger) Debug(msg string) {
	z.logger.Debug().Msg(msg)
}

func (z *Zerologger) Info(msg string) {
	z.logger.Info().Msg(msg)
}

func (z *Zerologger) Warn(msg string) {
	z.logger.Warn().Msg(msg)
}

func (z *Zerologger) Error(msg string) {
	z.logger.Error().Msg(msg)
}

func (z *Zerologger) Fatal(msg string) {
	z.logger.Fatal().Msg(msg)
}

func (z *Zerologger) WithContext(requestID string) Logger {
	childLogger := z.logger.With().Str("request_id", requestID).Logger()
	return &Zerologger{
		logger: childLogger,
	}
}

func (z *Zerologger) WithField(key string, value interface{}) Logger {
	childLogger := z.logger.With().Interface(key, value).Logger()
	return &Zerologger{
		logger: childLogger,
	}
}

func (z *Zerologger) WithFields(fields map[string]interface{}) Logger {
	childLogger := z.logger.With().Fields(fields).Logger()
	return &Zerologger{
		logger: childLogger,
	}
}
