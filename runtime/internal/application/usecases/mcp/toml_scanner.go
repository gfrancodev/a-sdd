package mcp

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const (
	tomlComment            = '#'
	tomlLineEnd            = '\n'
	tomlEscape             = '\\'
	tomlKeySeparator       = '.'
	tomlAssignment         = '='
	tomlJoiner             = ' '
	tomlHeaderOpening      = "["
	tomlHeaderClosing      = "]"
	tomlArrayHeaderOpening = "[["
	tomlArrayHeaderClosing = "]]"
	tomlListOpening        = "["
	tomlListClosing        = "]"
	tomlOpenings           = "[{"
	tomlClosings           = "]}"
	tomlBasicQuote         = `"`
	tomlLiteralQuote       = `'`
	tomlMultilineBasic     = `"""`
	tomlMultilineLiteral   = `'''`
	tomlTrue               = "true"
	tomlFalse              = "false"
	tomlLeadingLineEnd     = "\n"
	tomlLeadingWindowsEnd  = "\r\n"
)

var (
	// tomlQuotes are the string delimiters, the longest first so that a multiline one wins.
	tomlQuotes  = []string{tomlMultilineBasic, tomlMultilineLiteral, tomlBasicQuote, tomlLiteralQuote}
	tomlBareKey = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
	tomlFlags   = map[string]bool{tomlTrue: true, tomlFalse: false}

	// tomlSetters are the only keys of a server table that are read; every other key is skipped.
	tomlSetters = map[string]func(tomlScanner, *serverEntry, string){
		keyName:      tomlScanner.setName,
		keyCommand:   tomlScanner.setCommand,
		keyArguments: tomlScanner.setArguments,
		keyAddress:   tomlScanner.setAddress,
		keyType:      tomlScanner.setType,
		keyTransport: tomlScanner.setTransport,
		keyEnabled:   tomlScanner.setEnabled,
	}

	// tomlCharacters are the characters outside strings that end a line or start a comment.
	tomlCharacters = map[byte]func(tomlScanner, *tomlLines){
		tomlComment: tomlScanner.comment,
		tomlLineEnd: tomlScanner.lineEnd,
	}
)

// tomlScanner reads the MCP servers of a TOML configuration without a TOML library. It knows only
// what a server entry needs: table headers, keys, strings, booleans and lists of strings. A value
// it does not need is skipped, and text it cannot split into headers and keys, or a string or a
// list that is never closed, makes the whole file malformed.
type tomlScanner struct{}

// tomlLines is the walk that splits a text into logical lines: comments dropped and a list or an
// inline table that spans lines joined into one.
type tomlLines struct {
	text   string
	index  int
	depth  int
	quote  string
	broken bool
	line   strings.Builder
	lines  []string
}

// Tables reads the servers declared as tables named after the prefix, such as [mcp_servers.NAME]
// or [mcp_servers."a name"]. A nested table such as [mcp_servers.NAME.env] is not read.
func (s tomlScanner) Tables(content []byte, prefix []string) ([]serverEntry, bool) {
	return s.scan(content, prefix, false)
}

// Array reads the servers declared as an array of tables, such as [[mcp.servers]], each one with
// its name key.
func (s tomlScanner) Array(content []byte, prefix []string) ([]serverEntry, bool) {
	return s.scan(content, prefix, true)
}

func (s tomlScanner) scan(content []byte, prefix []string, arrayed bool) ([]serverEntry, bool) {
	lines, complete := s.lines(string(content))
	if !complete {
		return nil, false
	}
	collected := []*serverEntry{}
	var current *serverEntry
	for _, line := range lines {
		if strings.HasPrefix(line, tomlHeaderOpening) {
			path, arrayHeader, valid := s.header(line)
			if !valid {
				return nil, false
			}
			current = s.open(path, arrayHeader, prefix, arrayed)
			collected = append(collected, current)
			continue
		}
		path, value, valid := s.assignment(line)
		if !valid {
			return nil, false
		}
		s.assign(current, path, value, arrayed)
	}
	entries := []serverEntry{}
	for _, entry := range collected {
		if entry != nil && entry.name != "" {
			entries = append(entries, *entry)
		}
	}
	return entries, true
}

// open starts a server entry when the header names one, and nil for any other table.
func (s tomlScanner) open(path []string, arrayHeader bool, prefix []string, arrayed bool) *serverEntry {
	if arrayed {
		if arrayHeader && slices.Equal(path, prefix) {
			return &serverEntry{enabled: true}
		}
		return nil
	}
	if arrayHeader || len(path) != len(prefix)+1 || !slices.Equal(path[:len(prefix)], prefix) {
		return nil
	}
	return &serverEntry{name: path[len(prefix)], enabled: true}
}

func (s tomlScanner) assign(entry *serverEntry, path []string, value string, arrayed bool) {
	if entry == nil || len(path) != 1 || (path[0] == keyName && !arrayed) {
		return
	}
	if set, allowed := tomlSetters[path[0]]; allowed {
		set(s, entry, value)
	}
}

func (s tomlScanner) setName(entry *serverEntry, value string) {
	if name, isText := s.text(value); isText {
		entry.name = name
	}
}

func (s tomlScanner) setCommand(entry *serverEntry, value string) {
	if command, isText := s.text(value); isText {
		entry.command = []string{command}
		return
	}
	entry.command = s.texts(value)
}

func (s tomlScanner) setArguments(entry *serverEntry, value string) {
	entry.arguments = s.texts(value)
}

func (s tomlScanner) setAddress(entry *serverEntry, value string) {
	entry.address, _ = s.text(value)
}

func (s tomlScanner) setType(entry *serverEntry, value string) {
	if kind, isText := s.text(value); isText {
		entry.kind = kind
	}
}

// setTransport is read only when no type was declared; a type always wins.
func (s tomlScanner) setTransport(entry *serverEntry, value string) {
	if kind, isText := s.text(value); isText && entry.kind == "" {
		entry.kind = kind
	}
}

func (s tomlScanner) setEnabled(entry *serverEntry, value string) {
	if enabled, isFlag := tomlFlags[value]; isFlag {
		entry.enabled = enabled
	}
}

// lines splits the text into logical lines. The second result is false when a string or a list
// is never closed.
func (s tomlScanner) lines(text string) ([]string, bool) {
	walk := &tomlLines{text: text}
	for walk.index < len(walk.text) && !walk.broken {
		s.advance(walk)
	}
	s.flush(walk)
	return walk.lines, !walk.broken && walk.quote == "" && walk.depth == 0
}

func (s tomlScanner) advance(walk *tomlLines) {
	if walk.quote != "" {
		s.quoted(walk)
		return
	}
	if quote := s.quote(walk.text[walk.index:]); quote != "" {
		walk.quote = quote
		walk.line.WriteString(quote)
		walk.index += len(quote)
		return
	}
	character := walk.text[walk.index]
	if handle, special := tomlCharacters[character]; special {
		handle(s, walk)
		return
	}
	walk.depth += strings.Count(tomlOpenings, string(character)) - strings.Count(tomlClosings, string(character))
	walk.broken = walk.depth < 0
	walk.line.WriteByte(character)
	walk.index++
}

// quoted copies one character of a string, or its closing delimiter. A single line string that
// reaches the end of the line is never closed.
func (s tomlScanner) quoted(walk *tomlLines) {
	if strings.HasPrefix(walk.text[walk.index:], walk.quote) {
		walk.line.WriteString(walk.quote)
		walk.index += len(walk.quote)
		walk.quote = ""
		return
	}
	character := walk.text[walk.index]
	escapable := walk.quote == tomlBasicQuote || walk.quote == tomlMultilineBasic
	if escapable && character == tomlEscape && walk.index+1 < len(walk.text) {
		walk.line.WriteString(walk.text[walk.index : walk.index+2])
		walk.index += 2
		return
	}
	walk.broken = character == tomlLineEnd && len(walk.quote) == 1
	walk.line.WriteByte(character)
	walk.index++
}

func (s tomlScanner) comment(walk *tomlLines) {
	end := strings.IndexByte(walk.text[walk.index:], tomlLineEnd)
	if end < 0 {
		walk.index = len(walk.text)
		return
	}
	walk.index += end
}

// lineEnd ends a logical line, unless a list or an inline table is still open.
func (s tomlScanner) lineEnd(walk *tomlLines) {
	walk.index++
	if walk.depth > 0 {
		walk.line.WriteByte(tomlJoiner)
		return
	}
	s.flush(walk)
}

func (s tomlScanner) flush(walk *tomlLines) {
	if line := strings.TrimSpace(walk.line.String()); line != "" {
		walk.lines = append(walk.lines, line)
	}
	walk.line.Reset()
}

// header reads a table header and tells whether it opens an array of tables.
func (s tomlScanner) header(line string) ([]string, bool, bool) {
	arrayHeader := strings.HasPrefix(line, tomlArrayHeaderOpening) && strings.HasSuffix(line, tomlArrayHeaderClosing)
	width := len(tomlHeaderOpening)
	if arrayHeader {
		width = len(tomlArrayHeaderOpening)
	}
	if len(line) < 2*width || !strings.HasSuffix(line, tomlHeaderClosing) {
		return nil, false, false
	}
	path, valid := s.keys(line[width : len(line)-width])
	return path, arrayHeader, valid
}

// assignment splits a line at its first equals sign outside strings into a key and a value.
func (s tomlScanner) assignment(line string) ([]string, string, bool) {
	for index := 0; index < len(line); index++ {
		if s.quote(line[index:]) != "" {
			end := s.quoteEnd(line, index)
			if end < 0 {
				return nil, "", false
			}
			index = end - 1
			continue
		}
		if line[index] == tomlAssignment {
			path, valid := s.keys(line[:index])
			value := strings.TrimSpace(line[index+1:])
			return path, value, valid && value != ""
		}
	}
	return nil, "", false
}

// keys splits a dotted key into its parts, bare or quoted.
func (s tomlScanner) keys(text string) ([]string, bool) {
	segments, start := []string{}, 0
	for index := 0; index < len(text); index++ {
		if s.quote(text[index:]) != "" {
			end := s.quoteEnd(text, index)
			if end < 0 {
				return nil, false
			}
			index = end - 1
			continue
		}
		if text[index] == tomlKeySeparator {
			segments = append(segments, text[start:index])
			start = index + 1
		}
	}
	segments = append(segments, text[start:])
	path := make([]string, 0, len(segments))
	for _, segment := range segments {
		key, valid := s.key(strings.TrimSpace(segment))
		if !valid {
			return nil, false
		}
		path = append(path, key)
	}
	return path, true
}

func (s tomlScanner) key(segment string) (string, bool) {
	if tomlBareKey.MatchString(segment) {
		return segment, true
	}
	return s.text(segment)
}

// text decodes a value that is exactly one string.
func (s tomlScanner) text(value string) (string, bool) {
	quote := s.quote(value)
	if quote == "" || s.quoteEnd(value, 0) != len(value) {
		return "", false
	}
	inner := value[len(quote) : len(value)-len(quote)]
	decoders := map[string]func(string) (string, bool){
		tomlBasicQuote:       s.basic,
		tomlLiteralQuote:     s.literal,
		tomlMultilineBasic:   s.multiline,
		tomlMultilineLiteral: s.multiline,
	}
	return decoders[quote](inner)
}

func (s tomlScanner) basic(inner string) (string, bool) {
	decoded, err := strconv.Unquote(tomlBasicQuote + inner + tomlBasicQuote)
	return decoded, err == nil
}

func (s tomlScanner) literal(inner string) (string, bool) {
	return inner, true
}

func (s tomlScanner) multiline(inner string) (string, bool) {
	return strings.TrimPrefix(strings.TrimPrefix(inner, tomlLeadingWindowsEnd), tomlLeadingLineEnd), true
}

// texts reads the strings of a list; anything else in it, nested lists included, is skipped.
func (s tomlScanner) texts(value string) []string {
	texts := []string{}
	if !strings.HasPrefix(value, tomlListOpening) || !strings.HasSuffix(value, tomlListClosing) {
		return texts
	}
	inner, depth := value[len(tomlListOpening):len(value)-len(tomlListClosing)], 0
	for index := 0; index < len(inner); index++ {
		if s.quote(inner[index:]) != "" {
			end := s.quoteEnd(inner, index)
			if end < 0 {
				return texts
			}
			if text, isText := s.text(inner[index:end]); isText && depth == 0 {
				texts = append(texts, text)
			}
			index = end - 1
			continue
		}
		depth += strings.Count(tomlOpenings, inner[index:index+1]) - strings.Count(tomlClosings, inner[index:index+1])
	}
	return texts
}

func (s tomlScanner) quote(text string) string {
	for _, quote := range tomlQuotes {
		if strings.HasPrefix(text, quote) {
			return quote
		}
	}
	return ""
}

// quoteEnd returns the position after the string that starts at the position, or -1 when it is
// never closed.
func (s tomlScanner) quoteEnd(text string, start int) int {
	quote := s.quote(text[start:])
	escapable := quote == tomlBasicQuote || quote == tomlMultilineBasic
	for index := start + len(quote); index < len(text); index++ {
		if strings.HasPrefix(text[index:], quote) {
			return index + len(quote)
		}
		if escapable && text[index] == tomlEscape {
			index++
		}
	}
	return -1
}
