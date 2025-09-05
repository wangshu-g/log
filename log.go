package log

// MIT License
//
// Copyright (c) 2025 2560334673@qq.com wangshu-g https://github.com/wangshu-g/go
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
	"github.com/sirupsen/logrus"
	"strings"
)

var log *logrus.Logger = NewDefaultLog("info")

func GetLog() *logrus.Logger {
	return log
}

func ReInitLog(logLevel, prefix string) *logrus.Logger {
	if strings.TrimSpace(logLevel) == "" {
		prefix = "default"
	}
	log = NewLog(logLevel, prefix)
	return log
}

func NewDefaultLog(logLevel string) *logrus.Logger {
	return NewLog(logLevel, "default")
}

func NewLog(logLevel, prefix string) *logrus.Logger {
	logger := logrus.New()
	logger.SetFormatter(NewDefaultFormatter(prefix))
	level, err := logrus.ParseLevel(logLevel)
	if err != nil {
		panic(err)
	}
	logger.SetLevel(level)
	return logger
}
