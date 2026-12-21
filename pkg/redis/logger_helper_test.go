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
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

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

func TestDefaultLoggerHelperErrorAttr(t *testing.T) {
	t.Parallel()

	baseErr := errors.New("connection refused")
	codedErr := &testCodedError{code: 1001, message: "wallet is frozen"}
	wrappedErr := fmt.Errorf("transfer funds: %w", codedErr)

	testCases := []struct {
		name            string
		inputErr        error
		expectedKind    slog.Kind
		expectedMessage string
		expectedCalls   int
		expectedCode    int
	}{
		{
			name:            "plain error",
			inputErr:        baseErr,
			expectedKind:    slog.KindAny,
			expectedMessage: "[stub_scope]: connection refused",
			expectedCalls:   1,
		},
		{
			name:            "wrapped coded error",
			inputErr:        wrappedErr,
			expectedKind:    slog.KindAny,
			expectedMessage: "[stub_scope]: transfer funds: wallet is frozen",
			expectedCalls:   1,
			expectedCode:    1001,
		},
		{
			name:            "nil error",
			inputErr:        nil,
			expectedKind:    slog.KindString,
			expectedMessage: "",
			expectedCalls:   0,
		},
	}

	for _, tCase := range testCases {
		t.Run(tCase.name, func(t *testing.T) {
			t.Parallel()

			formatter := &stubErrorFormatter{}
			helper := newDefaultLoggerHelper(formatter)

			attr := helper.ErrorAttr(tCase.inputErr)
			if attr.Key != errorFieldKey {
				t.Errorf("unexpected attr key: %q, expected: %q", attr.Key, errorFieldKey)
			}

			if attr.Value.Kind() != tCase.expectedKind {
				t.Errorf("unexpected attr kind: %v, expected: %v", attr.Value.Kind(), tCase.expectedKind)
			}

			if formatter.errorOnlyCalls != tCase.expectedCalls {
				t.Errorf("unexpected formatter calls: %d, expected: %d", formatter.errorOnlyCalls, tCase.expectedCalls)
			}

			if tCase.inputErr == nil {
				if attr.Value.String() != "" {
					t.Errorf("unexpected nil error attr value: %q", attr.Value.String())
				}

				return
			}

			attrErr, ok := attr.Value.Any().(error)
			if !ok {
				t.Fatalf("expected attr value to preserve error type, got: %T", attr.Value.Any())
			}

			if attrErr.Error() != tCase.expectedMessage {
				t.Errorf("unexpected attr error message: %q, expected: %q", attrErr.Error(), tCase.expectedMessage)
			}

			if !errors.Is(attrErr, tCase.inputErr) {
				t.Errorf("expected formatted error to wrap original error")
			}

			if tCase.expectedCode != 0 {
				var target *testCodedError
				if !errors.As(attrErr, &target) {
					t.Fatalf("expected to extract coded error from %v", attrErr)
				}

				if target.code != tCase.expectedCode {
					t.Errorf("unexpected error code: %d, expected: %d", target.code, tCase.expectedCode)
				}

				if code, ok := formatter.ErrorCodeIsOneOf(attrErr, tCase.expectedCode); !ok || code != tCase.expectedCode {
					t.Errorf("expected formatter to detect code %d, got code=%d ok=%v", tCase.expectedCode, code, ok)
				}
			}
		})
	}
}

func TestDefaultLoggerHelperErrorAttrWithNilFormatter(t *testing.T) {
	t.Parallel()

	helper := newDefaultLoggerHelper(nil)

	nilAttr := helper.ErrorAttr(nil)
	if nilAttr.Key != errorFieldKey || nilAttr.Value.Kind() != slog.KindString || nilAttr.Value.String() != "" {
		t.Errorf("unexpected attr for nil error with nil formatter: %+v", nilAttr)
	}

	baseErr := errors.New("dial tcp: connection refused")
	attr := helper.ErrorAttr(baseErr)
	if attr.Key != errorFieldKey || attr.Value.Kind() != slog.KindAny {
		t.Fatalf("unexpected attr for non-nil error with nil formatter: %+v", attr)
	}

	attrErr, ok := attr.Value.Any().(error)
	if !ok {
		t.Fatalf("expected error type in attr, got: %T", attr.Value.Any())
	}

	if !errors.Is(attrErr, baseErr) {
		t.Errorf("expected attr error to wrap %v, got %v", baseErr, attrErr)
	}
}
