package mcp

import "bytes"

const (
	jsonQuote          = '"'
	jsonEscape         = '\\'
	jsonLineComment    = "//"
	jsonBlockOpening   = "/*"
	jsonBlockClosing   = "*/"
	jsonComma          = ","
	jsonLineEnd        = '\n'
	jsonClosings       = "}]"
	jsonWhitespace     = " \t\r\n"
	jsonQuoteCharacter = `"`
)

// jsoncStripper turns JSON with comments and trailing commas, as OpenCode accepts it, into JSON
// the standard decoder reads. Text inside strings is never changed. A block comment that is never
// closed is left in place, so the result does not parse and the file is reported as malformed.
type jsoncStripper struct{}

// jsoncPass walks a text once and copies what its actions keep.
type jsoncPass struct {
	text    []byte
	index   int
	output  []byte
	actions []jsoncAction
}

// jsoncAction runs where the text continues with its prefix.
type jsoncAction struct {
	prefix string
	run    func(*jsoncPass)
}

// Strip removes the comments first and then the commas that close an object or a list.
func (s jsoncStripper) Strip(content []byte) []byte {
	withoutComments := s.walk(content, []jsoncAction{
		{prefix: jsonQuoteCharacter, run: s.text},
		{prefix: jsonLineComment, run: s.lineComment},
		{prefix: jsonBlockOpening, run: s.blockComment},
	})
	return s.walk(withoutComments, []jsoncAction{
		{prefix: jsonQuoteCharacter, run: s.text},
		{prefix: jsonComma, run: s.trailingComma},
	})
}

func (s jsoncStripper) walk(content []byte, actions []jsoncAction) []byte {
	pass := &jsoncPass{text: content, output: make([]byte, 0, len(content)), actions: actions}
	for pass.index < len(pass.text) {
		s.step(pass)
	}
	return pass.output
}

func (s jsoncStripper) step(pass *jsoncPass) {
	rest := pass.text[pass.index:]
	for _, action := range pass.actions {
		if bytes.HasPrefix(rest, []byte(action.prefix)) {
			action.run(pass)
			return
		}
	}
	pass.output = append(pass.output, pass.text[pass.index])
	pass.index++
}

// text copies a string with its quotes, honoring escapes.
func (s jsoncStripper) text(pass *jsoncPass) {
	start := pass.index
	pass.index++
	for pass.index < len(pass.text) && pass.text[pass.index] != jsonQuote {
		pass.index += s.width(pass.text[pass.index])
	}
	pass.index = min(pass.index+1, len(pass.text))
	pass.output = append(pass.output, pass.text[start:pass.index]...)
}

func (s jsoncStripper) lineComment(pass *jsoncPass) {
	end := bytes.IndexByte(pass.text[pass.index:], jsonLineEnd)
	if end < 0 {
		pass.index = len(pass.text)
		return
	}
	pass.index += end
}

func (s jsoncStripper) blockComment(pass *jsoncPass) {
	end := bytes.Index(pass.text[pass.index+len(jsonBlockOpening):], []byte(jsonBlockClosing))
	if end < 0 {
		pass.output = append(pass.output, pass.text[pass.index:]...)
		pass.index = len(pass.text)
		return
	}
	pass.index += len(jsonBlockOpening) + end + len(jsonBlockClosing)
}

// trailingComma drops a comma when only whitespace separates it from the end of an object or a list.
func (s jsoncStripper) trailingComma(pass *jsoncPass) {
	following := bytes.TrimLeft(pass.text[pass.index+len(jsonComma):], jsonWhitespace)
	pass.index += len(jsonComma)
	if len(following) > 0 && bytes.IndexByte([]byte(jsonClosings), following[0]) >= 0 {
		return
	}
	pass.output = append(pass.output, jsonComma...)
}

// width is how many bytes a character of a string takes with what it escapes.
func (s jsoncStripper) width(character byte) int {
	if character == jsonEscape {
		return 2
	}
	return 1
}
