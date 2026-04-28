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

package identity

import (
	"errors"
	"io"
	"strings"
	"testing"

	digest "github.com/opencontainers/go-digest"
)

type errReader struct {
	err error
}

func (r errReader) Read(_ []byte) (int, error) {
	return 0, r.err
}

func TestFromReader(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		input := "test-from-reader"
		got, err := FromReader(strings.NewReader(input))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		want := digest.Canonical.FromString(input)
		if got != want {
			t.Fatalf("expected digest %s, got %s", want, got)
		}
	})

	t.Run("error", func(t *testing.T) {
		errBoom := errors.New("read failed")
		_, err := FromReader(errReader{err: errBoom})
		if !errors.Is(err, errBoom) {
			t.Fatalf("expected wrapped read error %v, got %v", errBoom, err)
		}
	})
}

func TestFromBytes(t *testing.T) {
	input := []byte("test-from-bytes")
	got := FromBytes(input)
	want := digest.Canonical.FromBytes(input)
	if got != want {
		t.Fatalf("expected digest %s, got %s", want, got)
	}
}

func TestFromString(t *testing.T) {
	input := "test-from-string"
	got := FromString(input)
	want := digest.Canonical.FromString(input)
	if got != want {
		t.Fatalf("expected digest %s, got %s", want, got)
	}
}

var _ io.Reader = errReader{}
