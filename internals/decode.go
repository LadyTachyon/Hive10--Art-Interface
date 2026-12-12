// internals package implements Run Length Encoding (RLE) expansion and
// compression logic, including recursive nesting and output size bounds.
package internals

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
)

// maxOutputSize caps the decoded output length (in bytes) to guard against
// excessive memory allocation during standard or recursive expansion.
const maxOutputSize = 50000

// groupRe matches a single non-nested RLE group in the form of "[<count> <string>]".
var groupRe = regexp.MustCompile(`\[(\d+) ([^\[\]]*)\]`)

// Decode expands valid RLE groups in input and returns the resulting text.
// It returns and error if the input is larger than maxOutputSize,
// input contains unbalanced or nested brackets, or input has an empty repeatable string.
func Decode(input string) (string, error) {
	if len(input) > maxOutputSize {
		return "", errors.New("decoded string too large")
	}

	cleaned := groupRe.ReplaceAllString(input, "")
	if strings.ContainsAny(cleaned, "[]") {
		return "", errors.New("unbalanced or nested brackets")
	}

	matches := groupRe.FindAllStringSubmatch(input, -1)

	for _, match := range matches {
		if match[2] == "" {
			return "", errors.New("empty string to repeat")
		}
	}

	return expandGroups(input)
}

// RecursiveDecode repeatedly expands RLE groups in input until no valid groups
// remain, supporting multi-level nested brackets and multi-pass decoding.
// It retuns an error if the input is larger than maxOutputSize, input contains unbalanced
// brackets, or input has an empty repeatable string.
func RecursiveDecode(input string) (string, error) {
	if len(input) > maxOutputSize {
		return "", errors.New("decoded string too large")
	}

	initialMatches := groupRe.FindAllStringSubmatch(input, -1)
	for _, match := range initialMatches {
		if match[2] == "" {
			return "", errors.New("empty string to repeat")
		}
	}
	for {
		if !groupRe.MatchString(input) {
			break
		}

		expanded, err := expandGroups(input)
		if err != nil {
			return "", err
		}

		input = expanded
	}

	if strings.ContainsAny(input, "[]") {
		return "", errors.New("unbalanced or nested brackets")
	}

	return input, nil
}

// expandGroups replaces each matched RLE group in s with its repeated string
// while tracking combined expansion size so total output length never exceeds maxOutputSize.
func expandGroups(s string) (string, error) {
	var combinedLen int
	var stepErr error

	result := groupRe.ReplaceAllStringFunc(s, func(match string) string {
		if stepErr != nil {
			return ""
		}

		parts := groupRe.FindStringSubmatch(match)
		count, err := validateCount(parts[1], parts[2])
		if err != nil {
			stepErr = err
			return ""
		}

		added := count * len(parts[2])
		if added < 0 || combinedLen+added > maxOutputSize {
			stepErr = errors.New("decoded string too large")
			return ""
		}

		combinedLen += added
		return strings.Repeat(parts[2], count)
	})

	if stepErr != nil {
		return "", stepErr
	}

	if len(result) > maxOutputSize {
		return "", errors.New("decoded string too large")
	}

	return result, nil
}

// validateCount parses coountStr as an unsigned base-10 integer and verifies it
// fits safely within maxOutputSize, both alone and multiplied by strToRepeat
func validateCount(countStr, strToRepeat string) (int, error) {
	count, err := strconv.ParseUint(countStr, 10, 64)
	if err != nil {
		return 0, errors.New("invalid count")
	}

	if count > uint64(maxOutputSize) {
		return 0, errors.New("decoded string too large")
	}

	strLen := uint64(len(strToRepeat))
	if strLen > 0 && count > uint64(maxOutputSize)/strLen {
		return 0, errors.New("decoded string too large")
	}

	return int(count), nil
}
