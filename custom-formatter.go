package log

// MIT License
//
// Copyright (c) 2025 2560334673@qq.com wangshu-g https://github.com/wangshu-g/log
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

import (
	"fmt"
	"github.com/sirupsen/logrus"
	"runtime"
	"strings"
	"time"
)

const OtherLogTemplate = Red + "%s | %s | %s   | %s:%d | %s\n" + Reset
const WarnLogTemplate = Yellow + "%s | %s | %s | %s:%d | %s\n" + Reset
const InfoLogTemplate = Blue + "%s | " + Green + "%s | " + Blue + "%s    | " + Green + "%s:%d | " + Cyan + "%s\n" + Reset

type DefaultFormatter struct {
	Prefix string
}

func NewDefaultFormatter(prefix string) *DefaultFormatter {
	return &DefaultFormatter{
		Prefix: prefix,
	}
}

func (f *DefaultFormatter) Format(entry *logrus.Entry) ([]byte, error) {
	_, file, line, ok := runtime.Caller(8)
	if !ok {
		_ = "unknown"
		line = 0
	}
	buffer := entry.Buffer
	datetime := entry.Time.Format(time.DateTime)
	level := strings.ToUpper(entry.Level.String())
	switch entry.Level {
	case logrus.DebugLevel, logrus.TraceLevel, logrus.ErrorLevel, logrus.FatalLevel, logrus.PanicLevel:
		fmt.Fprintf(buffer, OtherLogTemplate, f.Prefix, datetime, level, file, line, entry.Message)
	case logrus.WarnLevel:
		fmt.Fprintf(buffer, WarnLogTemplate, f.Prefix, datetime, level, file, line, entry.Message)
	case logrus.InfoLevel:
		fmt.Fprintf(buffer, InfoLogTemplate, f.Prefix, datetime, level, file, line, entry.Message)
	}
	return buffer.Bytes(), nil
}
