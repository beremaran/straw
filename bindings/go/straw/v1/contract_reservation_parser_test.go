package strawpb_test

import (
	"errors"
	"fmt"
	"strings"
)

type protoReservationSet struct {
	numbers map[int]bool
	names   map[string]bool
}

func (s *protoReservationSet) addNumber(n int)     { s.numbers[n] = true }
func (s *protoReservationSet) addName(name string) { s.names[name] = true }

func parseProtoReservations(src string) (map[string]*protoReservationSet, error) {
	reserved := map[string]*protoReservationSet{}

	var stack []string
	scopeName := ""
	wantScopeName := false

	i := 0
	for i < len(src) {
		c := src[i]
		switch {
		case c == '/' && i+1 < len(src) && (src[i+1] == '/' || src[i+1] == '*'):
			end, err := skipProtoComment(src, i)
			if err != nil {
				return nil, err
			}
			i = end
		case c == '"':
			end, err := skipProtoString(src, i)
			if err != nil {
				return nil, err
			}
			i = end
		case c == '{':
			stack = append(stack, scopeName)
			scopeName = ""
			i++
		case c == '}':
			if len(stack) == 0 {
				return nil, errors.New("unbalanced closing brace")
			}
			stack = stack[:len(stack)-1]
			i++
		case isProtoIdentChar(c):
			j := i
			for j < len(src) && isProtoIdentChar(src[j]) {
				j++
			}
			word := src[i:j]
			switch {
			case wantScopeName:
				scopeName = word
				wantScopeName = false
			case word == "message" || word == "enum":
				wantScopeName = true
			case word == "reserved":
				set, ok := scopeReservation(reserved, stack)
				if !ok {
					return nil, errors.New("reserved statement outside a message or enum")
				}
				end, err := parseProtoReservedStatement(src, j, set)
				if err != nil {
					return nil, err
				}
				i = end
				continue
			}
			i = j
		default:
			i++
		}
	}

	if len(stack) != 0 {
		return nil, fmt.Errorf("unbalanced braces: %d blocks left open", len(stack))
	}

	return reserved, nil
}

func scopeReservation(reserved map[string]*protoReservationSet, stack []string) (*protoReservationSet, bool) {
	var path strings.Builder
	for _, name := range stack {
		if name == "" {
			continue
		}
		if path.Len() > 0 {
			path.WriteByte('.')
		}
		path.WriteString(name)
	}
	if path.Len() == 0 {
		return nil, false
	}
	key := path.String()
	set, ok := reserved[key]
	if !ok {
		set = &protoReservationSet{numbers: map[int]bool{}, names: map[string]bool{}}
		reserved[key] = set
	}

	return set, true
}

func parseProtoReservedStatement(src string, pos int, set *protoReservationSet) (int, error) {
	i := pos
	for i < len(src) {
		c := src[i]
		switch {
		case c == ';':
			return i + 1, nil
		case c == ',':
			i++
		case isProtoSpace(c):
			i++
		case c == '/' && i+1 < len(src) && (src[i+1] == '/' || src[i+1] == '*'):
			end, err := skipProtoComment(src, i)
			if err != nil {
				return 0, err
			}
			i = end
		case c == '"':
			end, err := skipProtoString(src, i)
			if err != nil {
				return 0, err
			}
			set.addName(src[i+1 : end-1])
			i = end
		case isDigit(c):
			n, j := readProtoInt(src, i)
			k := skipProtoTrivia(src, j)
			if word, end, ok := protoIdentAt(src, k); ok && word == "to" {
				m, next, err := mustReadProtoInt(src, skipProtoTrivia(src, end))
				if err != nil {
					return 0, err
				}
				for v := n; v <= m; v++ {
					set.addNumber(v)
				}
				i = next
			} else {
				set.addNumber(n)
				i = j
			}
		default:
			return 0, fmt.Errorf("unexpected %q in reserved statement", c)
		}
	}

	return 0, errors.New("unterminated reserved statement")
}
