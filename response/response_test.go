package response

import (
	"encoding/base64"
	"fmt"
	"github.com/stretchr/testify/require"
	"log"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func initTestConfig(t *testing.T) *ResponseFile {
	Init("winaux", Version, filepath.Join("testdata", "config.yaml"))
	secrets, err := ReadSecretsDir(filepath.Join("testdata", "secrets"))
	require.Nil(t, err)
	r, err := NewResponseFile(secrets)
	require.Nil(t, err)
	return r
}

func TestResponseFile(t *testing.T) {
	r := initTestConfig(t)
	require.NotNil(t, r)
	//log.Printf("%s\n", FormatJSON(r))
}

func decode(t *testing.T, data string) string {
	decoded, err := base64.StdEncoding.DecodeString(data)
	require.Nil(t, err)
	return string(decoded)
}

// "WIFI_SSID.": "5F5F574946495F535349445F5F",
const ADMIN_PASSWD_LONG = "XwBfAEEARABNAEkATgBJAFMAVABSAEEAVABPAFIAXwBQAEEAUwBTAFcATwBSAEQAXwBfAEEAZABtAGkAbgBpAHMAdAByAGEAdABvAHIAUABhAHMAcwB3AG8AcgBkAA=="
const ADMIN_PASSWD_SHORT = "XwBfAEEARABNAEkATgBJAFMAVABSAEEAVABPAFIAXwBQAEEAUwBTAFcATwBSAEQAXwBfAFAAYQBzAHMAdwBvAHIAZAA="
const USER_PASSWD = "XwBfAFAAQQBTAFMAVwBPAFIARABfAF8AUABhAHMAcwB3AG8AcgBkAA=="

func TestEncodeBase64(t *testing.T) {
	values := map[string]string{
		"ADMINISTRATOR_PASSWORD.AdministratorPassword": ADMIN_PASSWD_LONG,
		"ADMINISTRATOR_PASSWORD.Password":              ADMIN_PASSWD_SHORT,
		"PASSWORD.Password":                            USER_PASSWD,
	}
	r := initTestConfig(t)
	for _, m := range r.Macros {
		if m.Encoding == "base64" {
			fmt.Printf("macro: %s\n", FormatJSON(m))
			mapped, ok := values[m.Key+"."+m.Suffix]
			require.True(t, ok)
			require.Equal(t, mapped, m.Pattern)
		}
	}
}

func TestReadSecretsDir(t *testing.T) {
	initTestConfig(t)
	fromDir, err := ReadSecretsDir(filepath.Join("testdata", "secrets"))
	require.Nil(t, err)
	log.Printf("dir: %s\n", FormatJSON(fromDir))
	fromConfig := map[string]string{}
	for k, v := range ViperGetStringMapString("secrets") {
		fromConfig[strings.ToUpper(k)] = v
	}
	log.Printf("config: %s\n", FormatJSON(fromConfig))
	require.Equal(t, fromDir, fromConfig)
}

func stripComments(lines []string) []string {
	pattern := regexp.MustCompile(`^[[:space:]]*<!--.*-->[[:space:]]*$`)
	stripped := []string{}
	for _, line := range lines {
		if !pattern.MatchString(line) {
			stripped = append(stripped, line)
		}
	}
	return stripped
}

func TestWrite(t *testing.T) {

	r := initTestConfig(t)

	generatedFilename := filepath.Join("testdata", "autounattend.xml")
	expectedFilename := filepath.Join("testdata", "expected.xml")

	count, err := r.Write(generatedFilename)
	require.Nil(t, err)
	require.NotZero(t, count)

	generated, err := ReadTemplate(generatedFilename)
	require.Nil(t, err)

	expected, err := ReadTemplate(expectedFilename)
	require.Nil(t, err)

	require.Equal(t, len(generated)-1, len(stripComments(generated)))
	require.Equal(t, len(expected)-1, len(stripComments(expected)))

	for i := range generated {
		if generated[i] != expected[i] {
			log.Printf("%d %s\n", i, generated[i])
		}
		require.Equal(t, generated[i], expected[i])
	}
	require.Equal(t, generated, expected)

}
