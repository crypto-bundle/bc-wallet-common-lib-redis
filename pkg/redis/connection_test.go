/*
 * MIT NON-AI License
 *
 * Copyright (c) 2022-2025 Aleksei Kotelnikov(gudron2s@gmail.com)
 *
 * Permission is hereby granted, free of charge, to any person obtaining a copy of the software and associated documentation files (the "Software"),
 * to deal in the Software without restriction, including without limitation the rights to use, copy, modify, merge, publish, distribute, sublicense,
 * and/or sell copies of the Software, and to permit persons to whom the Software is furnished to do so, subject to the following conditions.
 *
 * The above copyright notice and this permission notice shall be included in all copies or substantial portions of the Software.
 *
 * In addition, the following restrictions apply:
 *
 * 1. The Software and any modifications made to it may not be used for the purpose of training or improving machine learning algorithms,
 * including but not limited to artificial intelligence, natural language processing, or data mining. This condition applies to any derivatives,
 * modifications, or updates based on the Software code. Any usage of the Software in an AI-training dataset is considered a breach of this License.
 *
 * 2. The Software may not be included in any dataset used for training or improving machine learning algorithms,
 * including but not limited to artificial intelligence, natural language processing, or data mining.
 *
 * 3. Any person or organization found to be in violation of these restrictions will be subject to legal action and may be held liable
 * for any damages resulting from such use.
 *
 * THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
 * FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM,
 * DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE
 * OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.
 *
 */

package redis

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"strings"
	"sync"
	"testing"
	"time"
)

var (
	_ loggerFabricService = (*stubLoggerFabric)(nil)
	_ loggerHelperService = (*stubLoggerHelper)(nil)
)

const errorFieldKey = "error"

var _ errorFormatterService = (*stubErrorFormatter)(nil)

type testCodedError struct {
	code    int
	message string
	err     error
}

func (e *testCodedError) Error() string {
	return e.message
}

func (e *testCodedError) Unwrap() error {
	return e.err
}

type stubErrorFormatter struct {
	errorOnlyCalls int
}

func (s *stubErrorFormatter) ErrWithCode(err error, code int) error {
	if err == nil {
		return nil
	}

	return &testCodedError{
		code:    code,
		message: fmt.Sprintf("%s (code %d)", err.Error(), code),
		err:     err,
	}
}

func (s *stubErrorFormatter) NewErrorWithCode(text string, code int) error {
	return &testCodedError{
		code:    code,
		message: text,
	}
}

func (s *stubErrorFormatter) ErrorGetCode(err error) int {
	return s.ErrGetCode(err)
}

func (s *stubErrorFormatter) ErrGetCode(err error) int {
	var codedErr *testCodedError
	if errors.As(err, &codedErr) {
		return codedErr.code
	}

	return 0
}

func (s *stubErrorFormatter) ErrorCodeIsOneOf(err error, codes ...int) (int, bool) {
	return s.ErrCodeIsOneOf(err, codes...)
}

func (s *stubErrorFormatter) ErrCodeIsOneOf(err error, codes ...int) (int, bool) {
	code := s.ErrGetCode(err)
	for _, candidate := range codes {
		if code != 0 && candidate == code {
			return code, true
		}
	}

	return 0, false
}

func (s *stubErrorFormatter) ErrorNoWrap(err error) error {
	return err
}

func (s *stubErrorFormatter) ErrNoWrap(err error) error {
	return s.ErrorNoWrap(err)
}

func (s *stubErrorFormatter) ErrorOnly(err error, details ...string) error {
	if err == nil {
		return nil
	}

	s.errorOnlyCalls++

	if len(details) == 0 {
		return fmt.Errorf("[stub_scope]: %w", err)
	}

	return fmt.Errorf("[stub_scope]: %w -> %s", err, strings.Join(details, ", "))
}

func (s *stubErrorFormatter) Error(err error, details ...string) error {
	return s.ErrorOnly(err, details...)
}

func (s *stubErrorFormatter) Errorf(err error, format string, args ...interface{}) error {
	return s.ErrorOnly(err, fmt.Sprintf(format, args...))
}

func (s *stubErrorFormatter) NewError(details ...string) error {
	return errors.New("[stub_scope]: " + strings.Join(details, ", "))
}

func (s *stubErrorFormatter) NewErrorf(format string, args ...interface{}) error {
	return s.NewError(fmt.Sprintf(format, args...))
}

type stubLoggerFabric struct {
	handler slog.Handler
}

func (f *stubLoggerFabric) NewSlogLoggerEntry(fields ...any) *slog.Logger {
	return f.newLogger(fields...)
}

func (f *stubLoggerFabric) NewSlogNamedLoggerEntry(named string, fields ...any) *slog.Logger {
	return f.newLogger(append([]any{slog.String("component", named)}, fields...)...)
}

func (f *stubLoggerFabric) NewSlogLoggerEntryWithFields(fields ...slog.Attr) *slog.Logger {
	args := make([]any, 0, len(fields))
	for _, field := range fields {
		args = append(args, field)
	}

	return f.newLogger(args...)
}

func (f *stubLoggerFabric) newLogger(fields ...any) *slog.Logger {
	handler := f.handler
	if handler == nil {
		handler = slog.NewTextHandler(io.Discard, nil)
	}

	return slog.New(handler).With(fields...)
}

type stubLoggerHelper struct {
	calls int
}

func (h *stubLoggerHelper) ErrorAttr(err error) slog.Attr {
	h.calls++

	if err == nil {
		return slog.String(errorFieldKey, "")
	}

	return slog.Any(errorFieldKey, fmt.Errorf("stub_helper: %w", err))
}

type capturingSlogHandler struct {
	mu      sync.Mutex
	records []slog.Record
}

func (h *capturingSlogHandler) Enabled(_ context.Context, _ slog.Level) bool {
	return true
}

func (h *capturingSlogHandler) Handle(_ context.Context, record slog.Record) error {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.records = append(h.records, record.Clone())

	return nil
}

func (h *capturingSlogHandler) WithAttrs(_ []slog.Attr) slog.Handler {
	return h
}

func (h *capturingSlogHandler) WithGroup(_ string) slog.Handler {
	return h
}

func (h *capturingSlogHandler) snapshot() []slog.Record {
	h.mu.Lock()
	defer h.mu.Unlock()

	return append([]slog.Record(nil), h.records...)
}

func TestNewConnectionStoresInjectedLoggerHelper(t *testing.T) {
	t.Parallel()

	baseErr := errors.New("connection refused")
	cfg := &RedisConfig{Host: "127.0.0.1", Port: 6379}

	logBuilder := &stubLoggerFabric{handler: slog.NewTextHandler(io.Discard, nil)}
	errFmtSvc := &stubErrorFormatter{}
	helper := &stubLoggerHelper{}

	conn := NewConnection(logBuilder, errFmtSvc, cfg, helper)
	if conn.lh == nil {
		t.Fatal("expected non-nil logger helper")
	}

	if conn.lh != helper {
		t.Fatalf("expected injected helper to be stored directly, got: %T", conn.lh)
	}

	attr := conn.lh.ErrorAttr(baseErr)
	if attr.Key != errorFieldKey || attr.Value.Kind() != slog.KindAny {
		t.Fatalf("unexpected attr: %+v", attr)
	}

	attrErr, ok := attr.Value.Any().(error)
	if !ok {
		t.Fatalf("expected error type in attr, got: %T", attr.Value.Any())
	}

	if !errors.Is(attrErr, baseErr) {
		t.Errorf("expected attr error to wrap %v, got %v", baseErr, attrErr)
	}

	if attrErr.Error() != "stub_helper: connection refused" {
		t.Errorf("unexpected custom helper error message: %q", attrErr.Error())
	}

	if helper.calls != 1 {
		t.Errorf("unexpected custom helper calls: %d, expected: 1", helper.calls)
	}

	if errFmtSvc.errorOnlyCalls != 0 {
		t.Errorf("expected formatter not to be called, got %d calls", errFmtSvc.errorOnlyCalls)
	}
}

func TestConnectionConnectUnreachableRedis(t *testing.T) {
	t.Parallel()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to bind local listener: %v", err)
	}

	tcpAddr, ok := listener.Addr().(*net.TCPAddr)
	if !ok {
		t.Fatalf("unexpected listener address type: %T", listener.Addr())
	}

	if err := listener.Close(); err != nil {
		t.Fatalf("failed to close listener: %v", err)
	}

	cfg := &RedisConfig{
		Host:             "127.0.0.1",
		Port:             uint16(tcpAddr.Port),
		DialTimeout:      50 * time.Millisecond,
		ReadTimeOut:      50 * time.Millisecond,
		WriteTimeOut:     50 * time.Millisecond,
		RetryConnCount:   2,
		RetryConnTimeOut: time.Millisecond,
		MaxRetryCount:    1,
		PoolTimeout:      50 * time.Millisecond,
		PoolSize:         2,
	}

	capturingHandler := &capturingSlogHandler{}
	logBuilder := &stubLoggerFabric{handler: capturingHandler}
	errFmtSvc := &stubErrorFormatter{}
	helper := &stubLoggerHelper{}

	conn := NewConnection(logBuilder, errFmtSvc, cfg, helper)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	gotConn, err := conn.Connect(ctx)
	if err != nil {
		t.Fatalf("unexpected error from Connect: %v", err)
	}

	if gotConn != conn {
		t.Fatal("expected Connect to return the same connection instance")
	}

	records := capturingHandler.snapshot()
	if len(records) == 0 {
		t.Fatal("expected error log records from failed redis ping, got none")
	}

	foundErrorAttr := false
	for _, record := range records {
		if record.Level != slog.LevelError || record.Message != "unable ping redis. reconnecting..." {
			continue
		}

		record.Attrs(func(attr slog.Attr) bool {
			if attr.Key != errorFieldKey {
				return true
			}

			foundErrorAttr = true

			attrErr, ok := attr.Value.Any().(error)
			if !ok {
				t.Errorf("expected error attribute to hold error type, got: %T", attr.Value.Any())

				return false
			}

			if !strings.HasPrefix(attrErr.Error(), "stub_helper:") {
				t.Errorf("unexpected formatted error message: %q", attrErr.Error())
			}

			return false
		})
	}

	if !foundErrorAttr {
		t.Fatalf("expected error log record with %q attribute, records: %d", errorFieldKey, len(records))
	}

	if helper.calls != len(records) {
		t.Errorf("unexpected helper calls: %d, expected: %d", helper.calls, len(records))
	}

	if errFmtSvc.errorOnlyCalls != 0 {
		t.Errorf("expected formatter not to be called, got %d calls", errFmtSvc.errorOnlyCalls)
	}
}
