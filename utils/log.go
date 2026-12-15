// Package utils @author: Violet-Eva @date  : 2025/11/10 @notes :
package utils

import (
	"fmt"
	"os"
	"sync"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

type LogBuild struct {
	*lumberjack.Logger
	hasFile          bool
	hasConsole       bool
	consoleSeparator string
	hasRotation      bool
	rotationCycle    time.Duration
	rotationTime     string
	hasFunc          bool
	level            zapcore.Level
	loc              *time.Location
	nextTime         time.Time
	timer            *time.Timer
	done             chan struct{}
	wg               sync.WaitGroup
	skip             int
	addLoggerCore    []zapcore.Core
}

func NewLogBuild(hasFile, hasConsole bool, fileName string) *LogBuild {
	return &LogBuild{
		Logger: &lumberjack.Logger{
			Filename:  fileName,
			LocalTime: true,
		},
		loc:        time.Local,
		hasFile:    hasFile,
		hasConsole: hasConsole,
		done:       make(chan struct{}),
		level:      zapcore.InfoLevel,
	}
}

func (l *LogBuild) SetMaxSize(size int) *LogBuild {
	l.MaxSize = size
	return l
}

func (l *LogBuild) SetMaxAge(age int) *LogBuild {
	l.MaxAge = age
	return l
}

func (l *LogBuild) SetMaxBackups(size int) *LogBuild {
	l.MaxBackups = size
	return l
}

func (l *LogBuild) SetLocalTime(localTime bool) *LogBuild {
	l.LocalTime = localTime
	if !localTime {
		l.loc = time.UTC
	}
	return l
}

func (l *LogBuild) SetCompress(compress bool) *LogBuild {
	l.Compress = compress
	return l
}

func (l *LogBuild) SetConsoleSeparator(sep string) *LogBuild {
	l.consoleSeparator = sep
	return l
}

func (l *LogBuild) EnableDefaultRotation() *LogBuild {
	l.hasRotation = true
	l.rotationCycle = 24 * time.Hour
	l.rotationTime = "00:00:00"
	return l
}

func (l *LogBuild) EnableRotation(cycle time.Duration, time string) *LogBuild {
	l.hasRotation = true
	l.rotationCycle = cycle
	l.rotationTime = time
	return l
}

func (l *LogBuild) EnableFunc() *LogBuild {
	l.hasFunc = true
	return l
}

func (l *LogBuild) SetLevel(level zapcore.Level) *LogBuild {
	l.level = level
	return l
}

func (l *LogBuild) SetSkip(i int) *LogBuild {
	l.skip = i
	return l
}

func (l *LogBuild) AddLoggerCore(core ...zapcore.Core) *LogBuild {
	l.addLoggerCore = append(l.addLoggerCore, core...)
	return l
}

func (l *LogBuild) Close() {
	if l.hasRotation {
		close(l.done)
		l.wg.Wait()
	}
}

func timeEncoder(t time.Time, enc zapcore.PrimitiveArrayEncoder) {
	enc.AppendString(t.Format("2006-01-02 15:04:05.000000"))
}

func (l *LogBuild) getEncoderConfig() zapcore.EncoderConfig {
	consoleSeparator := "\t"
	if l.hasConsole {
		consoleSeparator = l.consoleSeparator
	}
	var funcKey string
	if l.hasFunc {
		funcKey = "func"
	}
	return zapcore.EncoderConfig{
		MessageKey:       "msg",
		LevelKey:         "level",
		TimeKey:          "time",
		NameKey:          "logger",
		CallerKey:        "line_num",
		FunctionKey:      funcKey,
		StacktraceKey:    "stacktrace",
		EncodeLevel:      zapcore.CapitalLevelEncoder,
		EncodeTime:       timeEncoder,
		EncodeDuration:   zapcore.StringDurationEncoder,
		EncodeCaller:     zapcore.ShortCallerEncoder,
		EncodeName:       zapcore.FullNameEncoder,
		ConsoleSeparator: consoleSeparator,
	}
}

func (l *LogBuild) Build() *zap.Logger {
	if l.hasRotation {
		l.startRotation()
	}

	var tee zapcore.Core
	jsonEncoderConfig := zapcore.NewJSONEncoder(l.getEncoderConfig())
	fileCore := zapcore.NewCore(jsonEncoderConfig, zapcore.AddSync(l.Logger), l.level)
	if l.hasConsole {
		consoleEncoderConfig := zapcore.NewConsoleEncoder(l.getEncoderConfig())
		consoleCore := zapcore.NewCore(consoleEncoderConfig, zapcore.AddSync(os.Stdout), l.level)
		tee = zapcore.NewTee(fileCore, consoleCore)
	} else {
		tee = fileCore
	}

	if l.addLoggerCore != nil {
		var core []zapcore.Core
		core = append(core, tee)
		core = append(core, l.addLoggerCore...)
		tee = zapcore.NewTee(core...)
	}

	return zap.New(tee, zap.AddCaller(), zap.AddCallerSkip(l.skip), zap.Development())
}

// startDailyRotation 启动一个 goroutine，指定间隔后的指定时间点触发日志轮转
func (l *LogBuild) startRotation() {
	t, err := time.ParseInLocation("15:04:05", l.rotationTime, l.loc)
	if err != nil {
		fmt.Printf("警告: 无法解析轮转时间 '%s'，将使用默认时间 00:00:00。错误: %v\n", l.rotationTime, err)
		t = time.Date(0, 0, 0, 0, 0, 0, 0, time.Local).Round(0)
	}
	now := time.Now().Round(0)
	l.nextTime = time.Date(now.Year(), now.Month(), now.Day(), t.Hour(), t.Minute(), t.Second(), 0, l.loc).Round(0)
	if now.After(l.nextTime) {
		l.nextTime = l.nextTime.Add(l.rotationCycle)
	}
	ch := make(chan struct{}, 1)
	ch <- struct{}{}
	l.wg.Add(1)
	go func() {
		defer l.wg.Done()
		for {
			select {
			case <-ch:
				if duration := l.nextTime.Sub(time.Now().Round(0)); duration >= 0 {
					l.timer = time.AfterFunc(duration, func() {
						l.rotateLog()
						l.nextTime = l.nextTime.Add(l.rotationCycle)
						ch <- struct{}{}
					})
				}
			case <-l.done:
				if l.timer != nil {
					l.timer.Stop()
				}
				return
			}
		}
	}()
}

func (l *LogBuild) rotateLog() {
	fmt.Println("触发日志轮转")
	if err := l.Rotate(); err != nil {
		fmt.Printf("日志轮转失败,报错: %v\n", err)
	}
}
