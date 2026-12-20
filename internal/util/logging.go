package util

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/alanjm0532/godock/internal/constants"
	"github.com/egoist/mygo"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

const (
	logDateLayout = "2006-01-02"
	logRetention  = 7
	maxLogSizeMB  = 1024
)

type dailyLogger struct {
	logger     *lumberjack.Logger
	currentDay string
	mu         sync.Mutex
}

func newDailyLogger(filename string) (*dailyLogger, error) {
	logger := &dailyLogger{
		logger: &lumberjack.Logger{
			Filename:  filename,
			MaxSize:   maxLogSizeMB,
			MaxAge:    logRetention,
			LocalTime: true,
		},
		currentDay: time.Now().In(time.Local).Format(logDateLayout),
	}

	info, err := os.Stat(filename)
	if err == nil {
		fileDay := info.ModTime().In(time.Local).Format(logDateLayout)
		if fileDay != logger.currentDay {
			if err := logger.logger.Rotate(); err != nil {
				return nil, err
			}
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}

	return logger, nil
}

func (l *dailyLogger) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	today := time.Now().In(time.Local).Format(logDateLayout)
	if today != l.currentDay {
		if err := l.logger.Rotate(); err != nil {
			return 0, err
		}
		l.currentDay = today
	}
	return l.logger.Write(p)
}

func (l *dailyLogger) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.logger.Close()
}

// Setup configures the process logger and returns a cleanup function.
// Development logs go to the console. Production logs are written to one file
// per local calendar day and old files are removed after seven days.
func Setup() (func(), error) {
	var (
		logger   *zap.Logger
		logSink  io.WriteCloser
		logClose func() error
	)

	if mygo.IsDev() {
		config := zap.NewDevelopmentConfig()
		config.OutputPaths = []string{"stdout"}
		var err error
		logger, err = config.Build()
		if err != nil {
			return nil, fmt.Errorf("build development logger: %w", err)
		}
	} else {
		logDir, err := mygo.App.Path(mygo.PathLogs)
		if err != nil {
			return nil, fmt.Errorf("get log directory: %w", err)
		}
		logSink, err = newDailyLogger(filepath.Join(logDir, constants.AppName+".log"))
		if err != nil {
			return nil, fmt.Errorf("create rotating log: %w", err)
		}
		logClose = logSink.Close

		encoderConfig := zap.NewProductionEncoderConfig()
		encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
		core := zapcore.NewCore(
			zapcore.NewJSONEncoder(encoderConfig),
			zapcore.AddSync(logSink),
			zap.InfoLevel,
		)
		logger = zap.New(core, zap.AddCaller())
	}

	undoStdLog := zap.RedirectStdLog(logger)
	undoGlobals := zap.ReplaceGlobals(logger)
	return func() {
		undoStdLog()
		undoGlobals()
		_ = logger.Sync()
		if logClose != nil {
			_ = logClose()
		}
	}, nil
}
