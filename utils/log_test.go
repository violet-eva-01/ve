// Package utils @author: Violet-Eva @date  : 2025/11/10 @notes :
package utils

import (
	"testing"
	"time"

	"go.uber.org/zap/zapcore"
)

func TestLog(t *testing.T) {
	logger := NewLogBuild(true, true, "/Users/dongyuan/image/log/fm.log").
		SetConsoleSeparator(" | ").SetCompress(true).SetMaxSize(1<<10).SetMaxBackups(180).
		EnableRotation(1*time.Minute, "17:50:00").SetLevel(zapcore.DebugLevel)
	defer logger.Close()
	log := logger.Build()
	log.Info("Hello World")
}
