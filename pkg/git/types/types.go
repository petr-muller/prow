/*
Copyright 2022 The Kubernetes Authors.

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

// Package types defines shared Git types and values.
package types

// PullRequestMergeType enumerates the types of merges used by Prow for either GitHub or Gerrit API
type PullRequestMergeType string

// Possible types of merges for the GitHub merge API
const (
	MergeMerge       PullRequestMergeType = "merge"
	MergeRebase      PullRequestMergeType = "rebase"
	MergeSquash      PullRequestMergeType = "squash"
	MergeIfNecessary PullRequestMergeType = "ifNecessary"
)

const (
	// SHA1HexLength is the length of a full hexadecimal SHA-1 object ID.
	SHA1HexLength = 40
	// SHA256HexLength is the length of a full hexadecimal SHA-256 object ID.
	SHA256HexLength = 64
)

// HasFullObjectIDLength reports whether len(s) equals the hexadecimal length of a
// SHA-1 or SHA-256 Git object ID.
func HasFullObjectIDLength(s string) bool {
	return len(s) == SHA1HexLength || len(s) == SHA256HexLength
}
