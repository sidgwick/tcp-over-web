package logger

import (
	"os"

	"github.com/rs/zerolog"
	lumberjack "gopkg.in/natefinch/lumberjack.v2"
)

var logger zerolog.Logger

func InitLogger() {
	// 1. 创建用于控制台输出的 ConsoleWriter（可读性更好的彩色输出）
	consoleWriter := zerolog.ConsoleWriter{
		Out:        os.Stderr, // 输出到标准错误
		TimeFormat: "2006-01-02 15:04:05",
	}

	// 2. 创建用于文件输出的写入器，这里使用 lumberjack 实现日志轮转
	fileWriter := &lumberjack.Logger{
		Filename:   "./logs/myapp.log", // 日志文件路径
		MaxSize:    10,                 // 每个日志文件最大尺寸（MB）
		MaxBackups: 3,                  // 保留的旧日志文件最大数量
		MaxAge:     28,                 // 保留旧日志文件的最大天数
		Compress:   true,               // 是否压缩备份的日志文件
	}

	// 3. 使用 MultiLevelWriter 将多个写入器组合成一个
	multiWriter := zerolog.MultiLevelWriter(consoleWriter, fileWriter)

	// 4. 将组合后的 multiWriter 设置为全局 Logger 的输出目标
	logger = zerolog.New(multiWriter).With().CallerWithSkipFrameCount(2).Timestamp().Logger()

	logger.Info()
}

func Info() *zerolog.Event {
	return logger.Info()
}

func Error() *zerolog.Event {
	return logger.Error()
}

func Debug() *zerolog.Event {
	return logger.Info()
}

func Trace() *zerolog.Event {
	return logger.Error()
}
