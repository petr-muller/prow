/*
Copyright The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

// Package sha describes the full-length object names used by Git.
package sha

import "fmt"

const (
	// SHA1Length is the length of a hexadecimal SHA-1 object name.
	SHA1Length = 40
	// SHA256Length is the length of a hexadecimal SHA-256 object name.
	SHA256Length = 64
)

// IsFullSHA reports whether s has the byte length of a SHA-1 or SHA-256 object name.
// It checks only length, regardless of the characters in s.
func IsFullSHA(s string) bool {
	return len(s) == SHA1Length || len(s) == SHA256Length
}

// Pattern returns an unanchored regexp fragment for a full-length object name.
// characterClass must be a single regexp class such as \w or [0-9a-f].
func Pattern(characterClass string) string {
	// A range like \w{40,64} also matches lengths 41 through 63.
	return fmt.Sprintf(`(?:%s{%d}|%s{%d})`, characterClass, SHA1Length, characterClass, SHA256Length)
}
