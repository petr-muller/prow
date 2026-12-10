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

package sha

import (
	"regexp"
	"strings"
	"testing"
)

func TestFullSHALengths(t *testing.T) {
	wordPattern := regexp.MustCompile(`^` + Pattern(`\w`) + `$`)
	hexPattern := regexp.MustCompile(`^` + Pattern(`[0-9a-f]`) + `$`)
	testCases := []struct {
		length int
		want   bool
	}{
		{length: 39},
		{length: 40, want: true},
		{length: 41},
		{length: 63},
		{length: 64, want: true},
		{length: 65},
	}
	for _, tc := range testCases {
		word := strings.Repeat("z", tc.length)
		hex := strings.Repeat("a", tc.length)
		if got := IsFullSHA(word); got != tc.want {
			t.Errorf("IsFullSHA with %d characters = %t, want %t", tc.length, got, tc.want)
		}
		if got := wordPattern.MatchString(word); got != tc.want {
			t.Errorf("word pattern with %d characters = %t, want %t", tc.length, got, tc.want)
		}
		if got := hexPattern.MatchString(hex); got != tc.want {
			t.Errorf("hex pattern with %d hex characters = %t, want %t", tc.length, got, tc.want)
		}
		if hexPattern.MatchString(word) {
			t.Errorf("hex pattern matched %d non-hex characters", tc.length)
		}
	}
}
