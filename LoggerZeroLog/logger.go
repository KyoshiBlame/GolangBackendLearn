package main

import (
	"go.uber.org/zap"
)

func foo(log *zap.Logger) {
	log.Error("some error")
}

func main() {
	logger, err := zap.NewDevelopment()
	if err != nil {
		panic(err)
	}

	logger.Debug("hello, logger")
	logger.Info("logger info level")
	logger.Warn("hello from warn")
	logger.Error("from error")
	foo(logger)
}
