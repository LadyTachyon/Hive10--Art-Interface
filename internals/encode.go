// internals package implements Run Length Encoding (RLE) expansion and
// compression logic, including recursive nesting and output size bounds.
package internals

import (
	"errors"
	"fmt"
	"strings"
)

// Encode converts raw text into an RLE string using a single compression pass..
// It returns and error if input already contains brackets to avoid producing ambiguous
// or malformed RLE syntax.
func Encode(input string) (string, error) {
	if strings.ContainsAny(input, "[]") {
		return "", errors.New("cannot encode strings containing brackets")
	}
	return encodeStep(input), nil
}

// RecursiveEncode repeatedly applies RLE compression passes to input,
// forming nested group such as "[2 [6 a][6 b]]" as long as each pass
// strictly reduces the total string length.
func RecursiveEncode(input string) (string, error) {
	if strings.ContainsAny(input, "[]") {
		return "", errors.New("cannot encode strings containing brackets")
	}

	bestResult := encodeStep(input)

	for {
		nextResult := encodeStep(bestResult)

		if len(nextResult) >= len(bestResult) {
			break
		}

		bestResult = nextResult
	}

	return bestResult, nil
}

// encodeStep performs a sinhle pass of RLE compression line by line, wrapping
// repeated substrings in "[<count> <pattern>]" only when doing so shortens
// the output compared to keeping the raw characters.
func encodeStep(input string) string {
	lines := strings.Split(input, "\n")

	for lineIdx, line := range lines {
		var result strings.Builder
		i := 0

		for i < len(line) {
			bestSavings := 0
			bestPattern := string(line[i])
			bestCount := 1

			for length := 1; length <= (len(line)-i)/2; length++ {
				pattern := line[i : i+length]

				count := 1
				for {
					start := i + count*length
					end := start + length

					if end > len(line) {
						break
					}

					if line[start:end] == pattern {
						count++
					} else {
						break
					}
				}

				if count > 1 {
					encodedStr := fmt.Sprintf("[%d %s]", count, pattern)
					rawLen := count * length
					savings := rawLen - len(encodedStr)

					if savings > 0 && savings > bestSavings {
						bestPattern = pattern
						bestCount = count
						bestSavings = savings
					}
				}
			}

			if bestSavings > 0 {
				result.WriteString(fmt.Sprintf("[%d %s]", bestCount, bestPattern))
			} else {
				result.WriteString(bestPattern)
			}
			i += len(bestPattern) * bestCount
		}

		lines[lineIdx] = result.String()
	}

	return strings.Join(lines, "\n")
}
