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
	"strings"
	"testing"

	digest "github.com/opencontainers/go-digest"
)

type errorReader struct{}

func (errorReader) Read(_ []byte) (int, error) {
	return 0, errors.New("read failed")
}

func TestHelpers(t *testing.T) {
	payload := "hello world"
	expected := digest.Canonical.FromString(payload)

	gotFromString := FromString(payload)
	if gotFromString != expected {
		t.Fatalf("FromString() got %q, expected %q", gotFromString, expected)
	}

	gotFromBytes := FromBytes([]byte(payload))
	if gotFromBytes != expected {
		t.Fatalf("FromBytes() got %q, expected %q", gotFromBytes, expected)
	}

	gotFromReader, err := FromReader(strings.NewReader(payload))
	if err != nil {
		t.Fatalf("FromReader() returned unexpected error: %v", err)
	}
	if gotFromReader != expected {
		t.Fatalf("FromReader() got %q, expected %q", gotFromReader, expected)
	}
}

func TestFromReaderError(t *testing.T) {
	got, err := FromReader(errorReader{})
	if err == nil {
		t.Fatal("FromReader() expected an error but got nil")
	}
	if got != "" {
		t.Fatalf("FromReader() digest should be empty on read error, got %q", got)
	}
}
