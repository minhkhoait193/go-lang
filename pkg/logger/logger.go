package logger

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"time"

	"github.com/natefinch/lumberjack"
	"github.com/rs/zerolog"
)

type LoggerConfig struct {
	Level      string
	Filename   string
	MaxSize    int
	MaxBackups int
	MaxAge     int
	Compress   bool
	IsDev      string
}

func NewLogger(config LoggerConfig) *zerolog.Logger {
	zerolog.TimeFieldFormat = time.RFC3339

	lv, err := zerolog.ParseLevel(config.Level)
	if err != nil {
		lv = zerolog.InfoLevel
	}
	zerolog.SetGlobalLevel(lv)

	var writer io.Writer

	if config.IsDev == "development" {
		writer = &PrettyJSONFormatter{Writer: os.Stdout}
	} else {
		writer = &lumberjack.Logger{
			Filename:   config.Filename,
			MaxSize:    config.MaxSize,
			MaxBackups: config.MaxBackups,
			MaxAge:     config.MaxAge,
			Compress:   config.Compress,
		}
	}
	logger := zerolog.New(writer).With().Timestamp().Logger()
	return &logger
}

type PrettyJSONFormatter struct {
	Writer io.Writer
}

func (w *PrettyJSONFormatter) Write(p []byte) (n int, err error) {

	var PrettyJSON bytes.Buffer

	err = json.Indent(&PrettyJSON, p, "", "  ")
	if err != nil {
		return w.Writer.Write(p)
	}
	return w.Writer.Write(PrettyJSON.Bytes())

}
