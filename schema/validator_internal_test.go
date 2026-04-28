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
	"strings"
	"testing"
)

func TestValidatorValidateUnknownMediaType(t *testing.T) {
	err := Validator("application/vnd.oci.unknown.v1+json").Validate(strings.NewReader(`{}`))
	if err == nil {
		t.Fatal("expected validator to fail for unknown media type")
	}
	if !strings.Contains(err.Error(), "no validator available") {
		t.Fatalf("expected unknown-validator error, got %v", err)
	}
}

func TestValidatorValidateNilMediaTypeValidator(t *testing.T) {
	const mediaType Validator = "application/vnd.oci.test.nil-validator.v1+json"

	originalFn, hadOriginal := validateByMediaType[mediaType]
	validateByMediaType[mediaType] = nil
	defer func() {
		if hadOriginal {
			validateByMediaType[mediaType] = originalFn
			return
		}
		delete(validateByMediaType, mediaType)
	}()

	err := mediaType.Validate(strings.NewReader(`{}`))
	if err == nil {
		t.Fatal("expected validator to fail when validateByMediaType function is nil")
	}
	if !strings.Contains(err.Error(), "internal error: mapValidate is nil") {
		t.Fatalf("expected nil-function error, got %v", err)
	}
}
