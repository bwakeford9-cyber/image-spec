// Copyright 2016 The Linux Foundation
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package schema

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

type alwaysErrorReader struct {
	err error
}

func (r alwaysErrorReader) Read(_ []byte) (int, error) {
	return 0, r.err
}

func TestSyntaxErrorError(t *testing.T) {
	se := &SyntaxError{msg: "syntax error message"}
	if got := se.Error(); got != "syntax error message" {
		t.Fatalf("expected error string %q, got %q", "syntax error message", got)
	}
}

func TestWrapSyntaxError(t *testing.T) {
	t.Run("non syntax error unchanged", func(t *testing.T) {
		orig := errors.New("not a syntax error")
		got := WrapSyntaxError(strings.NewReader("{}"), orig)
		if !errors.Is(got, orig) {
			t.Fatalf("expected original error, got %v", got)
		}
	})

	t.Run("syntax error wrapped", func(t *testing.T) {
		input := "{\n\"key\":\n}"
		var v any
		orig := json.Unmarshal([]byte(input), &v)
		if orig == nil {
			t.Fatal("expected syntax error")
		}

		got := WrapSyntaxError(strings.NewReader(input), orig)
		var serr *SyntaxError
		if !errors.As(got, &serr) {
			t.Fatalf("expected *SyntaxError, got %T", got)
		}
		if serr.Error() != orig.Error() {
			t.Fatalf("expected wrapped message %q, got %q", orig.Error(), serr.Error())
		}
		if serr.Offset == 0 {
			t.Fatalf("expected non-zero offset, got %d", serr.Offset)
		}
	})
}

func TestValidationErrorError(t *testing.T) {
	ve := ValidationError{
		Errs: []error{
			errors.New("first"),
			errors.New("second"),
		},
	}

	got := ve.Error()
	if !strings.Contains(got, "first") || !strings.Contains(got, "second") {
		t.Fatalf("expected formatted error list in %q", got)
	}
}

func TestValidatorValidateErrorPaths(t *testing.T) {
	t.Run("nil media-type validator", func(t *testing.T) {
		v := Validator("application/test-nil-validator")
		orig, had := validateByMediaType[v]
		validateByMediaType[v] = nil
		defer func() {
			if had {
				validateByMediaType[v] = orig
				return
			}
			delete(validateByMediaType, v)
		}()

		err := v.Validate(strings.NewReader("{}"))
		if err == nil {
			t.Fatal("expected error")
		}
		if !strings.Contains(err.Error(), "internal error: mapValidate is nil") {
			t.Fatalf("expected internal nil validator error, got %v", err)
		}
	})

	t.Run("reader read failure", func(t *testing.T) {
		v := Validator("application/test-read-failure")
		orig, had := validateByMediaType[v]
		called := false
		validateByMediaType[v] = func(_ []byte) error {
			called = true
			return nil
		}
		defer func() {
			if had {
				validateByMediaType[v] = orig
				return
			}
			delete(validateByMediaType, v)
		}()

		errBoom := errors.New("boom")
		err := v.Validate(alwaysErrorReader{err: errBoom})
		if err == nil {
			t.Fatal("expected error")
		}
		if !errors.Is(err, errBoom) {
			t.Fatalf("expected wrapped read error %v, got %v", errBoom, err)
		}
		if called {
			t.Fatal("validator function should not be called when source read fails")
		}
	})
}
