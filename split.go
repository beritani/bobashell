package bobashell

import (
	"errors"
	"strings"
)

// Split breaks a command line into arguments the way a POSIX shell does for
// quoting: whitespace separates arguments, single quotes keep text literally,
// double quotes keep whitespace and allow \" and \\, and a backslash outside
// quotes escapes the next character.
func Split(line string) ([]string, error) {
	var (
		args    []string
		cur     strings.Builder
		inArg   bool
		quote   rune
		escaped bool
	)
	for _, r := range line {
		switch {
		case escaped:
			if quote == '"' && r != '"' && r != '\\' {
				cur.WriteRune('\\')
			}
			cur.WriteRune(r)
			escaped = false
		case r == '\\' && quote != '\'':
			escaped, inArg = true, true
		case quote != 0:
			if r == quote {
				quote = 0
			} else {
				cur.WriteRune(r)
			}
		case r == '\'' || r == '"':
			quote, inArg = r, true
		case r == ' ' || r == '\t' || r == '\n':
			if inArg {
				args = append(args, cur.String())
				cur.Reset()
				inArg = false
			}
		default:
			cur.WriteRune(r)
			inArg = true
		}
	}
	if escaped {
		return nil, errors.New("unfinished escape at end of line")
	}
	if quote != 0 {
		return nil, errors.New("unclosed quote " + string(quote))
	}
	if inArg {
		args = append(args, cur.String())
	}
	return args, nil
}
