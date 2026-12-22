package hook

import "strings"

// commands splits a shell command line into its simple commands, each a list of
// words with the quotes removed. It also finds commands inside $(...),
// backticks and subshells. Heredoc bodies are text, not commands.
//
// It is a reader for the guard, not a shell: variables stay as written.
func commands(src string) [][]string {
	var out [][]string
	var words []string
	var word strings.Builder
	inWord := false
	endWord := func() {
		if inWord {
			words = append(words, word.String())
		}
		word.Reset()
		inWord = false
	}
	endCommand := func() {
		endWord()
		if len(words) > 0 {
			out = append(out, words)
		}
		words = nil
	}
	add := func(s string) { word.WriteString(s); inWord = true }
	// nested reads a substitution that starts at i and returns the index after it.
	nested := func(i int) int {
		var body string
		var next int
		if src[i] == '`' {
			end := strings.IndexByte(src[i+1:], '`')
			if end < 0 {
				end = len(src) - i - 1
			}
			body, next = src[i+1:i+1+end], min(i+end+2, len(src))
		} else {
			next = closing(src, i+2)
			body = strings.TrimSuffix(src[i+2:next], ")")
		}
		out = append(out, commands(body)...)
		add(src[i:next])
		return next
	}
	var heredocs []string

	for i := 0; i < len(src); {
		c := src[i]
		switch {
		case c == '\\' && i+1 < len(src):
			if src[i+1] != '\n' {
				add(src[i+1 : i+2])
			}
			i += 2
		case c == '\'':
			end := strings.IndexByte(src[i+1:], '\'')
			if end < 0 {
				end = len(src) - i - 1
			}
			add(src[i+1 : i+1+end])
			i = min(i+end+2, len(src))
		case c == '"':
			inWord = true
			for i++; i < len(src) && src[i] != '"'; {
				switch {
				case src[i] == '\\' && i+1 < len(src):
					if strings.IndexByte("\"\\$`", src[i+1]) >= 0 {
						add(src[i+1 : i+2])
					} else if src[i+1] != '\n' {
						add(src[i : i+2])
					}
					i += 2
				case src[i] == '`' || strings.HasPrefix(src[i:], "$("):
					i = nested(i)
				default:
					add(src[i : i+1])
					i++
				}
			}
			i++
		case c == '`' || strings.HasPrefix(src[i:], "$("):
			i = nested(i)
		case strings.HasPrefix(src[i:], "<<<"):
			endWord()
			i += 3
		case strings.HasPrefix(src[i:], "<<"):
			endWord()
			var delim string
			delim, i = heredocDelimiter(src, i+2)
			heredocs = append(heredocs, delim)
		case c == '\n':
			endCommand()
			i++
			for _, d := range heredocs {
				i = skipHeredoc(src, i, d)
			}
			heredocs = nil
		case c == '#' && !inWord:
			for i < len(src) && src[i] != '\n' {
				i++
			}
		case strings.IndexByte(";|&()", c) >= 0:
			// 2>&1 and &> are redirections, not separators.
			if c == '&' && (i > 0 && (src[i-1] == '>' || src[i-1] == '<') || i+1 < len(src) && src[i+1] == '>') {
				endWord()
				i++
				continue
			}
			endCommand()
			i++
		case c == '>' || c == '<':
			endWord()
			i++
		case c == ' ' || c == '\t' || c == '\r':
			endWord()
			i++
		default:
			add(src[i : i+1])
			i++
		}
	}
	endCommand()
	return out
}

// closing returns the index after the ")" that matches an already open "(".
func closing(src string, i int) int {
	depth := 1
	for ; i < len(src); i++ {
		switch src[i] {
		case '\\':
			i++
		case '\'':
			if end := strings.IndexByte(src[i+1:], '\''); end >= 0 {
				i += end + 1
			}
		case '(':
			depth++
		case ')':
			if depth--; depth == 0 {
				return i + 1
			}
		}
	}
	return len(src)
}

func heredocDelimiter(src string, i int) (string, int) {
	if i < len(src) && src[i] == '-' {
		i++
	}
	for i < len(src) && src[i] == ' ' {
		i++
	}
	start := i
	for i < len(src) && strings.IndexByte(" \t\n;|&<>)", src[i]) < 0 {
		i++
	}
	return strings.Trim(src[start:i], `'"\`), i
}

func skipHeredoc(src string, i int, delim string) int {
	for i < len(src) {
		line, _, more := strings.Cut(src[i:], "\n")
		i += len(line)
		if more {
			i++
		}
		if strings.TrimLeft(line, "\t") == delim {
			break
		}
	}
	return i
}
