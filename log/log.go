package logger

import (
	"fmt"
	"io"
	"log"
	"os"
)

// ANSI 颜色
const (
	ColorReset  = "\033[0m"
	ColorRed    = "\033[31m"
	ColorGreen  = "\033[32m"
	ColorYellow = "\033[33m"
	ColorBlue   = "\033[34m"
)

type Config struct {
	EnableFile bool
	FilePath   string
}

var (
	infoLogger  *log.Logger
	warnLogger  *log.Logger
	errorLogger *log.Logger
	debugLogger *log.Logger
	logFile     *os.File
	initialized bool
)

// InitLogger 初始化日志器，只调用一次
func InitLogger(cfg Config) error {
	if initialized {
		return nil
	}

	var writers []io.Writer
	writers = append(writers, os.Stdout)

	if cfg.EnableFile && cfg.FilePath != "" {
		var err error
		logFile, err = os.OpenFile(cfg.FilePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err != nil {
			return fmt.Errorf("failed to open log file: %v", err)
		}
		writers = append(writers, logFile)
	}

	multi := io.MultiWriter(writers...)

	// 使用默认 log 标志：含日期、时间、调用位置
	flags := log.Ldate | log.Ltime | log.Lshortfile

	infoLogger = log.New(multi, "", flags)
	warnLogger = log.New(multi, "", flags)
	errorLogger = log.New(multi, "", flags)
	debugLogger = log.New(multi, "", flags)

	initialized = true
	return nil
}

func Close() {
	if logFile != nil {
		logFile.Close()
	}
}

func Info(format string, v ...any) {
	if infoLogger != nil {
		infoLogger.Output(2, fmt.Sprintf("%s[INFO] %s%s", ColorGreen, fmt.Sprintf(format, v...), ColorReset))
	}
}
func Warn(format string, v ...any) {
	if warnLogger != nil {
		warnLogger.Output(2, fmt.Sprintf("%s[WARN] %s%s", ColorYellow, fmt.Sprintf(format, v...), ColorReset))
	}
}
func Error(format string, v ...any) {
	if errorLogger != nil {
		errorLogger.Output(2, fmt.Sprintf("%s[ERROR] %s%s", ColorRed, fmt.Sprintf(format, v...), ColorReset))
	}
}
func Debug(format string, v ...any) {
	if debugLogger != nil {
		debugLogger.Output(2, fmt.Sprintf("%s[DEBUG] %s%s", ColorBlue, fmt.Sprintf(format, v...), ColorReset))
	}
}

// 彩色输出
func colorWriter(w io.Writer, color string, prefix string) io.Writer {
	return &prefixWriter{
		w:      w,
		color:  color,
		prefix: prefix,
	}
}

type prefixWriter struct {
	w      io.Writer
	color  string
	prefix string
}

func (p *prefixWriter) Write(b []byte) (int, error) {
	formatted := fmt.Sprintf("%s%s%s%s", p.color, p.prefix, ColorReset, string(b))
	return p.w.Write([]byte(formatted))
}
