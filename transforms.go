package main

import (
	"fmt"
	"strconv"
	"strings"
)

// applyTransforms applies all transformations to the text
func applyTransforms(text string) string {
	text = convertHex(text)
	text = convertBin(text)
	text = convertCase(text)
	text = fixPunctuation(text)
	text = fixQuotes(text)
	text = fixAn(text)
	return text
}

// convertHex finds every (hex) tag and converts the previous word
// from hexadecimal to decimal
// Ex: "1E (hex)" -> "30"
func convertHex(text string) string {
	words := strings.Fields(text)
	result := []string{}

	for i, word := range words {
		if word == "(hex)" {
			if i == 0 {
				result = append(result, word)
				continue
			}
			// Replace the previous word in result with decimal version
			prevWord := words[i-1]
			decimal, err := strconv.ParseInt(prevWord, 16, 64)
			if err != nil {
				result = append(result, word)
				continue
			}
			result[len(result)-1] = fmt.Sprintf("%d", decimal)
		} else {
			result = append(result, word)
		}
	}

	return strings.Join(result, " ")
}

// convertBin finds every (bin) tag and converts the previous word
// from binary to decimal
// Ex: "1010 (bin)" -> "10"
func convertBin(text string) string {
	words := strings.Fields(text)
	result := []string{}

	for i, word := range words {
		if word == "(bin)" {
			if i == 0 {
				result = append(result, word)
				continue
			}
			prevWord := words[i-1]
			decimal, err := strconv.ParseInt(prevWord, 2, 64)
			if err != nil {
				result = append(result, word)
				continue
			}
			result[len(result)-1] = fmt.Sprintf("%d", decimal)
		} else {
			result = append(result, word)
		}
	}
	return strings.Join(result, " ")
}

// convertCase handles (up), (low), (cap) with and without numbers
// Ex: "hello (up)" -> "HELLO"
// Ex: "this is exciting (up, 2)" -> "this IS EXCITING"
func convertCase(text string) string {
	words := strings.Fields(text)
	result := []string{}
	i := 0

	for i < len(words) {
		word := words[i]

		// Check if this is the start of a split tag like "(up,"
		// If so, rejoin with next word before processing
		if i+1 < len(words) {
			w := strings.ToLower(word)
			if (strings.HasPrefix(w, "(cap,") ||
				strings.HasPrefix(w, "(up,") ||
				strings.HasPrefix(w, "(low,")) &&
				!strings.HasSuffix(w, ")") {
				// Rejoin the split tag
				word = word + " " + words[i+1]
				i++ // skip the next word since we consumed it
			}
		}

		tag, count := parseCaseTag(word)
		if tag == "" {
			result = append(result, word)
			i++
			continue
		}

		// Apply transformation to the last 'count' words in result
		for j := len(result) - count; j < len(result); j++ {
			if j < 0 {
				continue
			}
			switch tag {
			case "up":
				result[j] = strings.ToUpper(result[j])
			case "low":
				result[j] = strings.ToLower(result[j])
			case "cap":
				result[j] = strings.Title(result[j])
			}
		}
		i++
	}

	return strings.Join(result, " ")
}

// parseCaseTag checks if a word is a case tag and returns the tag type and count
// Ex: "(up)" -> "up", 1
// Ex: "(up, 3)" -> "up", 3
// Ex: "hello" -> "", 0
func parseCaseTag(word string) (string, int) {
	w := strings.ToLower(strings.TrimSpace(word))

	// Simple tags without numbers
	if w == "(up)" {
		return "up", 1
	}
	if w == "(low)" {
		return "low", 1
	}
	if w == "(cap)" {
		return "cap", 1
	}

	// Tags with numbers like (up, 2) or (cap, 6)
	if strings.HasPrefix(w, "(up,") {
		count := extractNumber(w)
		return "up", count
	}
	if strings.HasPrefix(w, "(low,") {
		count := extractNumber(w)
		return "low", count
	}
	if strings.HasPrefix(w, "(cap,") {
		count := extractNumber(w)
		return "cap", count
	}

	return "", 0
}

// extractNumber pulls the number out of a tag like "(up, 3)"
func extractNumber(tag string) int {
	start := strings.Index(tag, ",")
	if start == -1 {
		return 1
	}
	numStr := strings.TrimSpace(tag[start+1:])
	numStr = strings.TrimSuffix(numStr, ")")
	numStr = strings.TrimSpace(numStr)

	num, err := strconv.Atoi(numStr)
	if err != nil {
		return 1
	}
	return num
}

// fixPunctuation fixes spacing around punctuation marks
// Ex: "hello , world !" -> "hello, world!"
// Ex: "thinking ... you" -> "thinking... you"
func fixPunctuation(text string) string {
	// Step 1: Remove spaces before punctuation groups
	// This handles . , ! ? : ; and groups like ... !?
	result := ""
	i := 0
	runes := []rune(text)

	for i < len(runes) {
		current := runes[i]

		// Check if current character is punctuation
		if isPunct(current) {
			// Remove trailing space before this punctuation
			// by trimming the right side of result
			result = strings.TrimRight(result, " ")

			// Collect the full punctuation group
			// (handles ... or !? or !! etc)
			punctGroup := ""
			for i < len(runes) && isPunct(runes[i]) {
				punctGroup += string(runes[i])
				i++
			}
			result += punctGroup

			// Add a space after punctuation group
			// but only if there are more characters coming
			if i < len(runes) && runes[i] != ' ' {
				result += " "
			}
		} else {
			result += string(current)
			i++
		}
	}

	// Step 2: Clean up any double spaces created
	for strings.Contains(result, "  ") {
		result = strings.ReplaceAll(result, "  ", " ")
	}

	return strings.TrimSpace(result)
}

// isPunct returns true if a character is a punctuation mark we handle
func isPunct(r rune) bool {
	return r == '.' || r == ',' || r == '!' ||
		r == '?' || r == ':' || r == ';'
}

// fixQuotes removes spaces between single quotes and their content
// Ex: "' awesome '" -> "'awesome'"
// Ex: "' hello world '" -> "'hello world'"
func fixQuotes(text string) string {
	result := ""
	i := 0
	runes := []rune(text)
	inQuote := false

	for i < len(runes) {
		current := runes[i]

		if current == '\'' {
			if !inQuote {
				// Opening quote - trim spaces after it
				result += "'"
				i++
				// Skip any spaces immediately after opening quote
				for i < len(runes) && runes[i] == ' ' {
					i++
				}
				inQuote = true
			} else {
				// Closing quote - trim spaces before it
				result = strings.TrimRight(result, " ")
				result += "'"
				i++
				inQuote = false
			}
		} else {
			result += string(current)
			i++
		}
	}

	return result
}

// fixAn corrects 'a' to 'an' when the next word starts with a vowel or h
// Ex: "a amazing rock" -> "an amazing rock"
// Ex: "A hour ago" -> "An hour ago"
func fixAn(text string) string {
	words := strings.Fields(text)
	result := []string{}

	for i, word := range words {
		// Check if current word is 'a' or 'A'
		if (word == "a" || word == "A") && i+1 < len(words) {
			// Get the first character of the next word
			nextWord := words[i+1]
			firstChar := strings.ToLower(string([]rune(nextWord)[0]))

			// Check if next word starts with vowel or h
			if firstChar == "a" || firstChar == "e" ||
				firstChar == "i" || firstChar == "o" ||
				firstChar == "u" || firstChar == "h" {
				// Preserve the original case
				if word == "A" {
					result = append(result, "An")
				} else {
					result = append(result, "an")
				}
				continue
			}
		}
		result = append(result, word)
	}

	return strings.Join(result, " ")
}
