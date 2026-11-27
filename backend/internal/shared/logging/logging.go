package logging

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/natefinch/lumberjack.v2"
)

var secretPatten = regexp.MustCompile(`\b(hng_|sk-ant-|gh[pousr]_|github_pat_|(?i:bearer)\s+)[\w\-.~+/]+=*`)

func New(w io.Writer) *slog.Logger {
	home, _ := os.UserHomeDir()

	return slog.New(slog.NewJSONHandler(w, &slog.HandlerOptions{
		ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
			switch v := a.Value.Any().(type) {
			case string:
				return slog.String(a.Key, redact(v, home))
			case error:
				return slog.String(a.Key, redact(v.Error(), home))
			}

			return a
		},
	}))
}

func NewFile(name string) (*slog.Logger, io.Closer, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return nil, nil, err
	}

	file := &lumberjack.Logger{
		Filename:   filepath.Join(cache, "hangar", "logs", name+".log"),
		MaxSize:    10,
		MaxBackups: 5,
	}

	return New(file), file, nil
}

func redact(s, home string) string {
	if home != "" {
		s = strings.ReplaceAll(s, home, "~")
	}

	return secretPatten.ReplaceAllString(s, "${1}***")
}
