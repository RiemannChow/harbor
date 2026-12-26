// Copyright Project Harbor Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//    http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package lib

import (
	"strings"
	"unicode/utf8"
)

// Truncate appends suffix to str within n bytes, truncating str at a UTF-8
// boundary. If suffix alone exceeds the limit, only its fitting prefix is kept.
func Truncate(str, suffix string, n int) string {
	if n <= len(suffix) {
		return utf8Prefix(suffix, n)
	}
	return utf8Prefix(str, n-len(suffix)) + suffix
}

func utf8Prefix(s string, n int) string {
	if n <= 0 {
		return ""
	}
	if n >= len(s) {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}

// TruncateUTF8 truncates s to at most maxLen bytes, ensuring that the truncation boundary
// does not break a multi-byte UTF-8 character, and appends "..." if truncated.
// If len(s) <= maxLen, s is returned unmodified.
func TruncateUTF8(s string, maxLen int) string {
	s = strings.ToValidUTF8(s, "")
	if len(s) <= maxLen {
		return s
	}
	return Truncate(s, "...", maxLen)
}
