// internals package provides the core encoding and decoding logic for the art-decoder.
package internals

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
)

// Decode parses a strictly formatted RLE string and expands it.
// It rejects any nested brackets and returns an error if the input is malformed.
func Decode(input string) (string, error) {
	re := regexp.MustCompile(`\[(\d+) ([^\[\]]+)\]`)
	cleaned := re.ReplaceAllString(input, "")
	
	if strings.ContainsAny(cleaned, "[]") {
		return "", errors.New("unbalanced or nested brackets")
	}

	matches := re.FindAllStringSubmatch(input, -1)
	for _, match := range matches {
		count, err := strconv.Atoi(match[1])
		if err != nil || count < 0 {
			return "", errors.New("invalid count")
		}
	}

	return re.ReplaceAllStringFunc(input, func(match string) string {
		parts := re.FindStringSubmatch(match)
		count, _ := strconv.Atoi(parts[1])
		str := parts[2]

		return strings.Repeat(str, count)
	}), nil
}

// RecursiveDecode handles nested groups by repeatedly expanding the innermost
// brackets by excluding [ and ] from the payload.
func RecursiveDecode(input string) (string, error) {
	re := regexp.MustCompile(`\[(\d+) ([^\[\]]+)\]`)

	for {
		if !re.MatchString(input) {
			break
		}

		input = re.ReplaceAllStringFunc(input, func(match string) string {
			parts := re.FindStringSubmatch(match)
			count, _ := strconv.Atoi(parts[1])
			return strings.Repeat(parts[2], count)
		})
	}

	if strings.ContainsAny(input, "[]") {
		return "", errors.New("unbalanced or nested brackets")
	}

	return input, nil
}
