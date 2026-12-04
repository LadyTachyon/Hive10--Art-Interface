// internals package provides the core encoding and decoding logic for the art-decoder.
package internals

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
)

const maxOutputSize = 1 << 32

var groupRe = regexp.MustCompile(`\[(\d+) ([^\[\]]*)\]`)

// Decode parses a strictly formatted RLE string and expands it.
// It rejects any nested brackets and returns an error if the input is malformed.
func Decode(input string) (string, error) {
	cleaned := groupRe.ReplaceAllString(input, "")

	if strings.ContainsAny(cleaned, "[]") {
		return "", errors.New("unbalanced or nested brackets")
	}

	matches := groupRe.FindAllStringSubmatch(input, -1)

	for _, match := range matches {
		if match[2] == "" {
			return "", errors.New("empty string to repeat")
		}
		if _, err := validateCount(match[1], match[2]); err != nil {
			return "", err
		}
	}

	return groupRe.ReplaceAllStringFunc(input, func(match string) string {
		parts := groupRe.FindStringSubmatch(match)
		count, _ := validateCount(parts[1], parts[2])

		return strings.Repeat(parts[2], count)
	}), nil
}

// RecursiveDecode handles nested groups by repeatedly expanding the innermost
// brackets by excluding [ and ] from the payload.
func RecursiveDecode(input string) (string, error) {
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

		matches := groupRe.FindAllStringSubmatch(input, -1)

		for _, match := range matches {
			if _, err := validateCount(match[1], match[2]); err != nil {
				return "", err
			}
		}

		input = groupRe.ReplaceAllStringFunc(input, func(match string) string {
			parts := groupRe.FindStringSubmatch(match)
			count, _ := validateCount(parts[1], parts[2])
			return strings.Repeat(parts[2], count)
		})
	}

	if strings.ContainsAny(input, "[]") {
		return "", errors.New("unbalanced or nested brackets")
	}

	return input, nil
}

func validateCount(countStr string, strToRepeat string) (int, error) {
	count, err := strconv.ParseUint(countStr, 10, 64)
	if err != nil {
		return 0, errors.New("invalid count")
	}

	strLen := uint64(len(strToRepeat))

	if strLen > 0 && count > uint64(maxOutputSize)/strLen {
		return 0, errors.New("decoded string too large")
	}

	return int(count), nil
}
