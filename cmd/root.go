/*
Copyright © 2026 Matt Krueger <mkrueger@rstms.net>
All rights reserved.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are met:

 1. Redistributions of source code must retain the above copyright notice,
    this list of conditions and the following disclaimer.

 2. Redistributions in binary form must reproduce the above copyright notice,
    this list of conditions and the following disclaimer in the documentation
    and/or other materials provided with the distribution.

 3. Neither the name of the copyright holder nor the names of its contributors
    may be used to endorse or promote products derived from this software
    without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS "AS IS"
AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE
IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR PURPOSE
ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT HOLDER OR CONTRIBUTORS BE
LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL, EXEMPLARY, OR
CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT LIMITED TO, PROCUREMENT OF
SUBSTITUTE GOODS OR SERVICES; LOSS OF USE, DATA, OR PROFITS; OR BUSINESS
INTERRUPTION) HOWEVER CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN
CONTRACT, STRICT LIABILITY, OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE)
ARISING IN ANY WAY OUT OF THE USE OF THIS SOFTWARE, EVEN IF ADVISED OF THE
POSSIBILITY OF SUCH DAMAGE.
*/
package cmd

import (
	"os"

	"github.com/rstms/winresponse/response"
	"github.com/spf13/cobra"
)

var cfgFile string

var rootCmd = &cobra.Command{
	Version: "0.0.2",
	Use:     "winresponse OUTPUT_FILE",
	Short:   "autounattend.xml generator",
	Long: `
Generate a customized windows setup autounattend.xml file
`,
	Args: cobra.RangeArgs(0, 1),
	Run: func(cmd *cobra.Command, args []string) {
		secrets := map[string]string{}
		var err error
		secretsDir := ViperGetString("secrets")
		if secretsDir != "" {
			secrets, err = response.ReadSecretsDir(secretsDir)
			cobra.CheckErr(err)
		}
		r, err := response.NewResponseFile(secrets)
		cobra.CheckErr(err)
		template := ViperGetString("template")
		if template != "" {

			err := r.ReadTemplate(template)
			cobra.CheckErr(err)
		}
		filename := ViperGetString("output")
		if len(args) > 0 {
			filename = args[0]
		}
		if ViperGetBool("macros") {
			_, err := r.WriteMacros(filename)
			cobra.CheckErr(err)
			return
		}
		_, err = r.Write(filename)
		cobra.CheckErr(err)
	},
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	CobraInit(rootCmd)
	OptionString(rootCmd, "template", "r", "", "template filename")
	OptionString(rootCmd, "output", "o", "-", "output filename")
	OptionString(rootCmd, "administrator-password", "a", "", "administrator password or @filename")
	OptionString(rootCmd, "display-name", "n", "", "display user name ")
	OptionString(rootCmd, "hostname", "H", "", "hostname")
	OptionString(rootCmd, "password", "p", "", "user password or @filename")
	OptionString(rootCmd, "product-key", "k", "", "product key")
	OptionString(rootCmd, "username", "u", "", "username")
	OptionString(rootCmd, "wifi-password", "w", "", "wifi password or @filename")
	OptionString(rootCmd, "wifi-ssid", "s", "", "wifi SSID")
	OptionString(rootCmd, "windows-image-name", "i", "", "windows image name")
	OptionSwitch(rootCmd, "macros", "", "output configuration macros")
	OptionSwitch(rootCmd, "json", "", "output macros in json")
	OptionString(rootCmd, "secrets", "", "", "read secrets from dir")
}
