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

func TestSyntaxErrorError(t *testing.T) {
	e := &SyntaxError{msg: "syntax error"}
	if got := e.Error(); got != "syntax error" {
		t.Fatalf("SyntaxError.Error() got %q, expected %q", got, "syntax error")
	}
}

func TestWrapSyntaxError(t *testing.T) {
	const src = "{\n\"a\":\n}"

	var parsed map[string]interface{}
	err := json.Unmarshal([]byte(src), &parsed)
	if err == nil {
		t.Fatal("expected json.Unmarshal to fail")
	}
	var jsonErr *json.SyntaxError
	if !errors.As(err, &jsonErr) {
		t.Fatalf("expected *json.SyntaxError, got %T", err)
	}

	wrapped := WrapSyntaxError(strings.NewReader(src), err)
	var serr *SyntaxError
	if !errors.As(wrapped, &serr) {
		t.Fatalf("WrapSyntaxError() returned %T, expected *SyntaxError", wrapped)
	}

	if serr.Offset != jsonErr.Offset {
		t.Fatalf("WrapSyntaxError() offset got %d, expected %d", serr.Offset, jsonErr.Offset)
	}
	expectedLine, expectedCol := expectedLineCol(src, jsonErr.Offset)
	if serr.Line != expectedLine {
		t.Fatalf("WrapSyntaxError() line got %d, expected %d", serr.Line, expectedLine)
	}
	if serr.Col != expectedCol {
		t.Fatalf("WrapSyntaxError() col got %d, expected %d", serr.Col, expectedCol)
	}
}

func TestWrapSyntaxErrorNonSyntaxError(t *testing.T) {
	src := strings.NewReader("{}")
	err := errors.New("not a syntax error")

	wrapped := WrapSyntaxError(src, err)
	if !errors.Is(wrapped, err) {
		t.Fatalf("WrapSyntaxError() should return original error, got %v", wrapped)
	}
}

func TestValidationErrorError(t *testing.T) {
	e := ValidationError{Errs: []error{errors.New("first"), errors.New("second")}}
	if got := e.Error(); got != "[first second]" {
		t.Fatalf("ValidationError.Error() got %q, expected %q", got, "[first second]")
	}
}

func expectedLineCol(src string, offset int64) (line int, col int) {
	for i := int64(0); i < offset; i++ {
		if src[i] == '\n' {
			line++
			col = 1
			continue
		}
		col++
	}

	return line, col
}
