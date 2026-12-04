// internals package provides the core encoding and decoding logic for the art-decoder.
package internals

import (
	"errors"
	"fmt"
	"strings"
)

// Encode converts raw text into an RLE string. It returns and error if the input
// already contains brackets to prevent generating invalid RLE data.
func Encode(input string) (string, error) {
	if strings.ContainsAny(input, "[]") {
		return "", errors.New("cannot encode strings containing brackets")
	}
	return encodeStep(input), nil
}

// Recursive applies Encode repeatedly to compress repeating blocks of
// already encoded text (e.g, [2 [6 a][6 b]]).
func RecursiveEncode(input string) (string, error) {
	if strings.ContainsAny(input, "[]") {
		return "", errors.New("cannot encode strings containing brackets")
	}

	bestResult := encodeStep(input)

	// Keep encoding the result until the output stops shrinking.
	for {
		nextResult := encodeStep(bestResult)

		if len(nextResult) >= len(bestResult) {
			break
		}

		bestResult = nextResult
	}

	return bestResult, nil
}

// encodeStep performs a sinhle pass of RLE compression.
// It otimises by only wrapping runs that strictly save characters.
func encodeStep(input string) string {
	lines := strings.Split(input, "\n")

	for lineIdx, line := range lines {
		var result strings.Builder
		i := 0

		for i < len(line) {
			bestSavings := 0
			bestPattern := string(line[i])
			bestCount := 1

			// Only look for patterns up to half the remaining length, as anything
			// longer cannot repeat more than once.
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
					// Only encode if the compressed version is strictly shorter.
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
