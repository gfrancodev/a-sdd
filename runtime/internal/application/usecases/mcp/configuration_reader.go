package mcp

import (
	"bytes"
	"encoding/json"
	"net/url"
	"path/filepath"
	"sort"
	"strings"
	"unicode"

	"github.com/gfrancodev/a-sdd/runtime/internal/domain/entities"
	"github.com/gfrancodev/a-sdd/runtime/internal/domain/policies"
)

const (
	keyName      = "name"
	keyCommand   = "command"
	keyArguments = "args"
	keyAddress   = "url"
	keyType      = "type"
	keyTransport = "transport"
	keyEnabled   = "enabled"
	keyDisabled  = "disabled"

	// keyServerAddress is the address key of Antigravity, which also accepts url.
	keyServerAddress = "serverUrl"

	asddExecutable      = "asdd"
	asddGroupArgument   = "mcp"
	asddServeArgument   = "serve"
	windowsExecutable   = ".exe"
	windowsSeparator    = `\`
	unixSeparator       = "/"
	assignmentCharacter = "="
	flagPrefix          = "-"
	quoteCharacters     = `"'`

	// droppedCharacter tells strings.Map to leave a character out.
	droppedCharacter = -1
)

// byteOrderMark is the mark some editors write at the start of a UTF-8 file.
var byteOrderMark = []byte{0xEF, 0xBB, 0xBF}

// remoteTransports are the declared types that name a remote transport, normalized to lower case
// with hyphens.
var remoteTransports = map[string]string{
	entities.McpTransportHTTP:           entities.McpTransportHTTP,
	entities.McpTransportSSE:            entities.McpTransportSSE,
	entities.McpTransportStreamableHTTP: entities.McpTransportStreamableHTTP,
	"streamablehttp":                    entities.McpTransportStreamableHTTP,
}

// serverEntry is what a configuration declares for one server, before the allow-list. The
// command and the arguments are kept only to name the executable and to recognize the A-SDD
// server; they never leave this package.
type serverEntry struct {
	name      string
	command   []string
	arguments []string
	address   string
	kind      string
	enabled   bool
}

// configurationReader turns the content of a configuration file into server entries, and the
// entries into servers that hold only the fields of the allow-list.
type configurationReader struct {
	projectKeys []string
	toml        tomlScanner
	jsonc       jsoncStripper
}

// newConfigurationReader creates the reader. The project root is the key Claude Code files the
// private servers of a project under, written with the separators of the system and with slashes.
func newConfigurationReader(projectRoot string) configurationReader {
	keys := []string{projectRoot}
	if slashed := filepath.ToSlash(projectRoot); slashed != projectRoot {
		keys = append(keys, slashed)
	}
	return configurationReader{projectKeys: keys}
}

// Entries parses the content in the format of the location. The second result is false when the
// content does not parse; a file that parses and declares no server has no entries.
func (r configurationReader) Entries(content []byte, location serverLocation) ([]serverEntry, bool) {
	parsers := map[serverFormat]func([]byte, []string) ([]serverEntry, bool){
		formatJSON:       r.json,
		formatJSONC:      r.commented,
		formatTOMLTables: r.toml.Tables,
		formatTOMLArray:  r.toml.Array,
	}
	parse, known := parsers[location.format]
	if !known {
		return nil, false
	}
	return parse(bytes.TrimPrefix(content, byteOrderMark), location.keys)
}

// Servers applies the allow-list: name, harness, scope, source, transport, the base name of the
// executable of a local server, the host of the address of a remote one and whether it is enabled.
// The arguments only decide whether the entry is the A-SDD server. Text that looks like a secret
// is redacted by the firewall even in those fields, and control characters are dropped so that a
// name cannot drive the terminal that prints it.
func (r configurationReader) Servers(entries []serverEntry, location serverLocation, firewall policies.SecretFirewall) []entities.McpServer {
	servers := make([]entities.McpServer, 0, len(entries))
	for _, entry := range entries {
		executable, tail := r.executable(entry.command)
		server := entities.McpServer{
			Name: r.printable(firewall, entry.name), Harness: location.harness, Scope: location.scope, Source: location.display(),
			Transport: r.transport(entry), Enabled: entry.enabled,
			Asdd: r.asdd(executable, append(tail, entry.arguments...)),
		}
		if server.Transport == entities.McpTransportStdio {
			server.Executable = r.printable(firewall, executable)
		}
		if server.Transport != entities.McpTransportStdio {
			server.Host = r.printable(firewall, r.host(entry.address))
		}
		servers = append(servers, server)
	}
	sort.SliceStable(servers, func(first int, second int) bool { return servers[first].Name < servers[second].Name })
	return servers
}

func (r configurationReader) commented(content []byte, keys []string) ([]serverEntry, bool) {
	return r.json(r.jsonc.Strip(content), keys)
}

func (r configurationReader) json(content []byte, keys []string) ([]serverEntry, bool) {
	if !json.Valid(content) {
		return nil, false
	}
	value, found := r.member(json.RawMessage(content), keys)
	if !found {
		return []serverEntry{}, true
	}
	return r.entries(value), true
}

// member follows the keys through nested objects. A key that is missing, or a value that is not
// an object on the way, means the file declares no server there.
func (r configurationReader) member(value json.RawMessage, keys []string) (json.RawMessage, bool) {
	current := value
	for _, key := range keys {
		object := map[string]json.RawMessage{}
		if json.Unmarshal(current, &object) != nil {
			return nil, false
		}
		next, found := r.lookup(object, key)
		if !found {
			return nil, false
		}
		current = next
	}
	return current, true
}

func (r configurationReader) lookup(object map[string]json.RawMessage, key string) (json.RawMessage, bool) {
	candidates := []string{key}
	if key == projectRootKey {
		candidates = r.projectKeys
	}
	for _, candidate := range candidates {
		if value, found := object[candidate]; found {
			return value, true
		}
	}
	return nil, false
}

// entries reads the servers as an object of entries keyed by name or as a list of entries that
// carry their name. An entry that is not an object, or a listed one without a name, is skipped.
func (r configurationReader) entries(value json.RawMessage) []serverEntry {
	entries := []serverEntry{}
	named := map[string]json.RawMessage{}
	if json.Unmarshal(value, &named) == nil {
		for name, raw := range named {
			fields := map[string]json.RawMessage{}
			if json.Unmarshal(raw, &fields) == nil && fields != nil {
				entries = append(entries, r.entry(name, fields))
			}
		}
		return entries
	}
	listed := []json.RawMessage{}
	if json.Unmarshal(value, &listed) != nil {
		return entries
	}
	for _, raw := range listed {
		fields := map[string]json.RawMessage{}
		if json.Unmarshal(raw, &fields) != nil {
			continue
		}
		if name, isText := r.text(fields[keyName]); isText && name != "" {
			entries = append(entries, r.entry(name, fields))
		}
	}
	return entries
}

// entry reads only the keys of the allow-list and the arguments; every other key is never decoded.
func (r configurationReader) entry(name string, fields map[string]json.RawMessage) serverEntry {
	entry := serverEntry{name: name, enabled: true}
	entry.command = r.command(fields[keyCommand])
	entry.arguments, _ = r.texts(fields[keyArguments])
	entry.address, _ = r.text(fields[keyAddress])
	if entry.address == "" {
		entry.address, _ = r.text(fields[keyServerAddress])
	}
	entry.kind, _ = r.text(fields[keyType])
	if entry.kind == "" {
		entry.kind, _ = r.text(fields[keyTransport])
	}
	if enabled, isFlag := r.flag(fields[keyEnabled]); isFlag {
		entry.enabled = enabled
	}
	if disabled, isFlag := r.flag(fields[keyDisabled]); isFlag && disabled {
		entry.enabled = false
	}
	return entry
}

// command reads a command written as one text or as a list whose first item is the executable.
func (r configurationReader) command(raw json.RawMessage) []string {
	if text, isText := r.text(raw); isText {
		return []string{text}
	}
	list, _ := r.texts(raw)
	return list
}

func (r configurationReader) text(raw json.RawMessage) (string, bool) {
	text := ""
	if len(raw) == 0 || json.Unmarshal(raw, &text) != nil {
		return "", false
	}
	return text, true
}

func (r configurationReader) texts(raw json.RawMessage) ([]string, bool) {
	list := []string{}
	if len(raw) == 0 || json.Unmarshal(raw, &list) != nil {
		return []string{}, false
	}
	return list, true
}

func (r configurationReader) flag(raw json.RawMessage) (bool, bool) {
	value := false
	if len(raw) == 0 || json.Unmarshal(raw, &value) != nil {
		return false, false
	}
	return value, true
}

// executable returns the base name of the program a command starts and the words written after
// it. A command written as one text is cut at the first space, unless its program is quoted, and
// the base name is cut at a space again, so that nothing after the program reaches it. A word
// that sets a variable or starts with a hyphen is not a program, and no name is given.
func (r configurationReader) executable(command []string) (string, []string) {
	if len(command) == 0 {
		return "", []string{}
	}
	program, tail := r.program(strings.TrimSpace(command[0]))
	tail = append(tail, command[1:]...)
	words := strings.Fields(program[strings.LastIndexAny(program, unixSeparator+windowsSeparator)+1:])
	if len(words) == 0 || strings.Contains(words[0], assignmentCharacter) || strings.HasPrefix(words[0], flagPrefix) {
		return "", tail
	}
	return words[0], tail
}

func (r configurationReader) program(text string) (string, []string) {
	if text != "" && strings.ContainsAny(text[:1], quoteCharacters) {
		closing := strings.IndexByte(text[1:], text[0])
		if closing >= 0 {
			return text[1 : closing+1], strings.Fields(text[closing+2:])
		}
	}
	words := strings.Fields(text)
	if len(words) == 0 {
		return "", []string{}
	}
	return words[0], words[1:]
}

// transport is stdio for an entry with a command; otherwise the remote transport it declares, or
// http when it only has an address.
func (r configurationReader) transport(entry serverEntry) string {
	if len(entry.command) > 0 && strings.TrimSpace(entry.command[0]) != "" {
		return entities.McpTransportStdio
	}
	declared := strings.ReplaceAll(strings.ToLower(strings.TrimSpace(entry.kind)), "_", "-")
	if transport, known := remoteTransports[declared]; known {
		return transport
	}
	if strings.TrimSpace(entry.address) != "" {
		return entities.McpTransportHTTP
	}
	return entities.McpTransportUnknown
}

// host returns the host of an address and its port. Credentials, path, query and fragment are
// dropped, and an address that does not parse has no host.
func (r configurationReader) host(address string) string {
	parsed, err := url.Parse(strings.TrimSpace(address))
	if err != nil {
		return ""
	}
	return parsed.Host
}

// printable redacts what looks like a secret and drops control characters.
func (r configurationReader) printable(firewall policies.SecretFirewall, text string) string {
	return strings.Map(func(character rune) rune {
		if unicode.IsControl(character) {
			return droppedCharacter
		}
		return character
	}, firewall.Redact(text))
}

// asdd reports whether an entry starts the A-SDD server: the program asdd with mcp and serve
// among its arguments.
func (r configurationReader) asdd(executable string, arguments []string) bool {
	if strings.TrimSuffix(strings.ToLower(executable), windowsExecutable) != asddExecutable {
		return false
	}
	group, serve := false, false
	for _, argument := range arguments {
		group = group || argument == asddGroupArgument
		serve = serve || argument == asddServeArgument
	}
	return group && serve
}
