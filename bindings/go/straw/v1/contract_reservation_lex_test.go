package strawpb_test

import (
	"errors"
	"strconv"
	"strings"
)

func skipProtoComment(src string, i int) (int, error) {
	if src[i+1] == '/' {
		end := strings.IndexByte(src[i:], '\n')
		if end < 0 {
			return len(src), nil
		}

		return i + end, nil
	}

	end := strings.Index(src[i:], "*/")
	if end < 0 {
		return 0, errors.New("unterminated block comment")
	}

	return i + end + 2, nil
}

func skipProtoString(src string, i int) (int, error) {
	for j := i + 1; j < len(src); j++ {
		switch src[j] {
		case '\\':
			j++
		case '"':
			return j + 1, nil
		}
	}

	return 0, errors.New("unterminated string literal")
}

func skipProtoTrivia(src string, i int) int {
	for i < len(src) {
		c := src[i]
		if isProtoSpace(c) {
			i++
			continue
		}
		if c == '/' && i+1 < len(src) && (src[i+1] == '/' || src[i+1] == '*') {
			end, err := skipProtoComment(src, i)
			if err != nil {
				return i
			}
			i = end
			continue
		}

		return i
	}

	return i
}

func readProtoInt(src string, i int) (int, int) {
	j := i
	for j < len(src) && isDigit(src[j]) {
		j++
	}
	value, _ := strconv.Atoi(src[i:j])

	return value, j
}

func mustReadProtoInt(src string, i int) (int, int, error) {
	if i >= len(src) || !isDigit(src[i]) {
		return 0, i, errors.New("expected a number in reserved range")
	}

	value, j := readProtoInt(src, i)

	return value, j, nil
}

func protoIdentAt(src string, i int) (string, int, bool) {
	if i >= len(src) || !isProtoIdentChar(src[i]) {
		return "", i, false
	}
	j := i
	for j < len(src) && isProtoIdentChar(src[j]) {
		j++
	}

	return src[i:j], j, true
}

func isProtoIdentChar(c byte) bool {
	return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || isDigit(c)
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

func isProtoSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r'
}
