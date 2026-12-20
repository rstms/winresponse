package response

import (
	_ "embed"
	"os"
	"regexp"
	"strings"
)

const PRODUCT_KEY_PATTERN = "XXXXX-XXXXX-XXXXX-XXXXX-XXXXX"

var PRODUCT_KEY_REGEX = regexp.MustCompile(`^[A-Z0-9]{5}-[A-Z0-9]{5}-[A-Z0-9]{5}-[A-Z0-9]{5}-[A-Z0-9]{5}$`)

type Macro struct {
	Key      string
	Encoding string
	Suffix   string
	Pattern  string
	Value    string
	Encoded  string
}

func (m *Macro) LookupValue() (string, error) {
	value := ViperGetString(strings.ToLower(m.Key))
	if strings.HasPrefix(value, "@") {
		filename := strings.TrimLeft(value, "@")
		data, err := os.ReadFile(filename)
		if err != nil {
			return "", Fatal(err)
		}
		value = strings.TrimSpace(string(data))
	}
	if value == "" {
		value = os.Getenv("XML_" + strings.ToUpper(m.Key))
	}
	if value == "" {
		return "", Fatalf("missing value: %s", m.Key)
	}
	return value, nil
}

func (m *Macro) SetValue(args map[string]string) error {
	var ok bool
	var err error
	m.Value, ok = args[m.Key]
	if !ok || m.Value == "" {
		m.Value, err = m.LookupValue()
		if err != nil {
			return Fatal(err)
		}
	}
	if m.Value == "" {
		return Fatalf("missing value: %s", m.Key)
	}
	m.Encoded, err = m.Encode(m.Value + m.Suffix)
	if err != nil {
		return Fatal(err)
	}
	switch m.Key {
	case "PRODUCT_KEY":
		m.Pattern = PRODUCT_KEY_PATTERN
		if !PRODUCT_KEY_REGEX.MatchString(m.Value) {
			return Fatalf("invalid product key: %s", m.Value)
		}
	default:
		m.Pattern, err = m.Encode("__" + m.Key + "__" + m.Suffix)
		if err != nil {
			return Fatal(err)
		}
	}
	return nil
}

func (m *Macro) Encode(value string) (string, error) {
	var err error
	var encoded string
	switch m.Encoding {
	case "", "text":
		encoded = value
	case "base64":
		encoded, err = EncodeBase64(value)
		if err != nil {
			return "", Fatal(err)
		}
	case "hex":
		encoded, err = EncodeHex(value)
		if err != nil {
			return "", Fatal(err)
		}
	default:
		return "", Fatalf("unknown encoding: %s", m.Encoding)
	}
	return encoded, nil
}
