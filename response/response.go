package response

import (
	"bytes"
	_ "embed"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf16"
)

const Version = "0.0.3"

//go:embed template.xml
var templateData []byte

const DefaultWindowsImageName = "Windows 11 Pro"
const DefaultWifiSecurityType = "WPA3SAE"

var AUTHENTICATION_REGEX = regexp.MustCompile(`^([[:space:]]*&lt;authentication&gt;)([^&]*)(&lt;/authentication&gt;[[:space:]]*)$`)

var DefaultProductKeys map[string]string = map[string]string{
	"Windows 11 Home":       "YTMG3-N6DKC-D18P2-9D6F8-5D8D4",
	"Windows 11 Pro":        "VK7JG-NPQT8-HYMC4-XY62C-J9C8J",
	"Windows 11 Education":  "6TPJF-8DV8T-62YQW-2CR7V-BW9C7",
	"Windows 11 Enterprise": "NPPR9-FWDCX-D2C8J-9B7C7-8Q3CJ",
}

type ResponseFile struct {
	Macros        []Macro
	TemplateLines []string
	verbose       bool
	debug         bool
}

func setDefault(args map[string]string, key, value string) {
	_, ok := args[key]
	if !ok {
		args[key] = value
	}
}

func NewResponseFile(args map[string]string) (*ResponseFile, error) {
	//log.Printf("args: %s\n", FormatJSON(args))
	if args == nil {
		args = map[string]string{}
	}

	setDefault(args, "WINDOWS_IMAGE_NAME", DefaultWindowsImageName)
	setDefault(args, "WIFI_SECURITY_TYPE", DefaultWifiSecurityType)

	r := ResponseFile{
		TemplateLines: parseLines(templateData),
		verbose:       ViperGetBool("verbose"),
		debug:         ViperGetBool("debug"),
		Macros:        []Macro{},
	}

	_, err := r.AddMacro(args, "ADMINISTRATOR_PASSWORD", "base64", "Password")
	if err != nil {
		return nil, Fatal(err)
	}
	_, err = r.AddMacro(args, "ADMINISTRATOR_PASSWORD", "base64", "AdministratorPassword")
	if err != nil {
		return nil, Fatal(err)
	}
	username, err := r.AddMacro(args, "USERNAME", "", "")
	if err != nil {
		return nil, Fatal(err)
	}
	_, ok := args["DISPLAY_NAME"]
	if !ok {
		args["DISPLAY_NAME"] = username.Value
	}
	_, err = r.AddMacro(args, "DISPLAY_NAME", "", "")
	if err != nil {
		return nil, Fatal(err)
	}
	_, err = r.AddMacro(args, "HOSTNAME", "", "")
	if err != nil {
		return nil, Fatal(err)
	}
	_, err = r.AddMacro(args, "PASSWORD", "base64", "Password")
	if err != nil {
		return nil, Fatal(err)
	}
	_, err = r.AddMacro(args, "WIFI_PASSWORD", "", "")
	if err != nil {
		return nil, Fatal(err)
	}
	_, err = r.AddMacro(args, "WIFI_SSID", "", "")
	if err != nil {
		return nil, Fatal(err)
	}
	_, err = r.AddMacro(args, "WIFI_SSID", "hex", "")
	if err != nil {
		return nil, Fatal(err)
	}
	_, err = r.AddMacro(args, "WIFI_SECURITY_TYPE", "", "")
	if err != nil {
		return nil, Fatal(err)
	}
	_, err = r.AddMacro(args, "WINDOWS_IMAGE_NAME", "", "")
	if err != nil {
		return nil, Fatal(err)
	}

	err = r.ValidateProductKey(args)
	if err != nil {
		return nil, Fatal(err)
	}

	//log.Printf("macros: %s\n", FormatJSON(r))

	for _, macro := range r.Macros {
		if macro.Pattern == "" {
			return nil, Fatalf("missing pattern: %s", macro.Key)
		}
		if macro.Value == "" {
			return nil, Fatalf("missing value: %s", macro.Key)
		}
		if macro.Encoded == "" {
			return nil, Fatalf("missing encoded value: %s", macro.Key)
		}
	}

	return &r, nil
}

func (r *ResponseFile) AddMacro(args map[string]string, key, encoding, suffix string) (*Macro, error) {
	macro := Macro{
		Key:      key,
		Encoding: encoding,
		Suffix:   suffix,
	}
	err := macro.SetValue(args)
	if err != nil {
		return nil, Fatal(err)
	}
	r.Macros = append(r.Macros, macro)
	return &macro, nil
}

func (r *ResponseFile) ReadTemplate(filename string) error {
	lines, err := ReadTemplate(filename)
	if err != nil {
		return Fatal(err)
	}
	r.TemplateLines = lines
	return nil
}

func (r *ResponseFile) Write(filename string) (int, error) {
	ofp := os.Stdout
	if filename != "-" {
		var err error
		ofp, err = os.Create(filename)
		if err != nil {
			return 0, Fatal(err)
		}
		defer ofp.Close()
	}
	data, err := r.ExpandTemplate()
	if err != nil {
		return 0, Fatal(err)
	}
	//log.Printf("writing %d bytes\n", len(data))
	count, err := ofp.Write(data)
	if err != nil {
		return 0, Fatal(err)
	}
	//log.Printf("count=%d\n", count)
	return count, nil
}

func (r *ResponseFile) WriteMacros(filename string) (int, error) {
	var count int
	ofp := os.Stdout
	if filename != "-" {
		ofp, err := os.Create(filename)
		if err != nil {
			return 0, Fatal(err)
		}
		defer ofp.Close()
	}
	values := map[string]string{}
	for _, macro := range r.Macros {
		values[macro.Key] = macro.Value
	}
	if ViperGetBool("json") {
		c, err := fmt.Fprintf(ofp, "%s\n", FormatJSON(values))
		if err != nil {
			return 0, Fatal(err)
		}
		count += c
	} else {
		for key, value := range values {
			c, err := fmt.Fprintf(ofp, "%s=%s\n", key, value)
			if err != nil {
				return 0, Fatal(err)
			}
			count += c
		}
	}
	return count, nil
}

func (r *ResponseFile) ExpandTemplate() ([]byte, error) {
	olines := []string{}
	for _, line := range r.TemplateLines {
		line, err := r.ExpandLine(line)
		if err != nil {
			return nil, Fatal(err)
		}
		olines = append(olines, line)
	}
	return []byte(strings.Join(olines, "\n") + "\n"), nil
}

func EncodeBase64(value string) (string, error) {
	elements := utf16.Encode([]rune(value))
	var buf bytes.Buffer
	err := binary.Write(&buf, binary.LittleEndian, elements)
	if err != nil {
		return "", Fatalf("failed converting uint16 to bytes")
	}
	return base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}

func EncodeHex(value string) (string, error) {
	encoded := ""
	for _, b := range []byte(value) {
		encoded += fmt.Sprintf("%02X", b)
	}
	return encoded, nil
}

func (r *ResponseFile) ExpandLine(line string) (string, error) {

	if !strings.Contains(line, "<!--https://schneegans.de/") {
		matches := AUTHENTICATION_REGEX.FindStringSubmatch(line)
		if len(matches) == 4 {
			//log.Printf("matches: %d %s\n", len(matches), FormatJSON(matches))
			macro, err := r.GetMacro("WIFI_SECURITY_TYPE")
			if err != nil {
				return "", Fatal(err)
			}
			//log.Printf("old: %s\n", line)
			line = matches[1] + macro.Encoded + matches[3]
			//log.Printf("new: %s\n", line)
		}
		for _, macro := range r.Macros {
			if strings.Contains(line, macro.Pattern) {
				return strings.ReplaceAll(line, macro.Pattern, macro.Encoded), nil
			}
		}
	}
	return line, nil
}

func (r *ResponseFile) GetMacro(key string) (*Macro, error) {
	for _, macro := range r.Macros {
		if macro.Key == key {
			return &macro, nil
		}
	}
	return nil, Fatalf("missing value: %s", key)
}

func ReadSecretsDir(path string) (map[string]string, error) {
	secrets := map[string]string{}
	entries, err := os.ReadDir(path)
	if err != nil {
		return secrets, Fatal(err)
	}
	for _, entry := range entries {
		name := entry.Name()
		prefix, key, ok := strings.Cut(name, "_")
		if ok && prefix == "XML" {
			data, err := os.ReadFile(filepath.Join(path, name))
			if err != nil {
				return secrets, Fatal(err)
			}
			secrets[key] = strings.TrimSpace(string(data))
		}
	}
	return secrets, nil
}

func parseLines(data []byte) []string {
	lines := []string{}
	for _, line := range strings.Split(string(data), "\n") {
		lines = append(lines, strings.TrimRight(line, "\r\t"))
	}
	return lines
}

func ReadTemplate(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, Fatal(err)
	}
	return parseLines(data), nil
}

func (r *ResponseFile) ValidateProductKey(args map[string]string) error {
	_, err := r.AddMacro(args, "PRODUCT_KEY", "", "")
	if err != nil {
		image, err := r.GetMacro("WINDOWS_IMAGE_NAME")
		if err != nil {
			return Fatal(err)
		}
		value, ok := DefaultProductKeys[image.Value]
		if !ok {
			return Fatalf("missing default product key for %s", image.Value)
		}
		_, err = r.AddMacro(map[string]string{"PRODUCT_KEY": value}, "PRODUCT_KEY", "", "")
		if err != nil {
			return Fatal(err)
		}
	}
	return nil
}
