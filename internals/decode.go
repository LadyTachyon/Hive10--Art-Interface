// internals package provides the core encoding and decoding logic for the art-decoder.
package internals

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
)

const maxOutputSize = 200000

var groupRe = regexp.MustCompile(`\[(\d+) ([^\[\]]*)\]`)

// Decode parses a strictly formatted RLE string and expands it.
// It rejects any nested brackets and returns an error if the input is malformed.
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

// RecursiveDecode handles nested groups by repeatedly expanding the innermost
// brackets by excluding [ and ] from the payload.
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

// expandGroups replaces all matched RLE groups in s while tracking the
// combined output length so total expansion never exceeds maxOutputSize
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
