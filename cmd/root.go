/*
Copyright © 2025 Topotal, Inc.

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in
all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
THE SOFTWARE.
*/
package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/topotal/waroom-client-go/waroom"
	configcmd "github.com/topotal/waroomctl/cmd/config"
	"github.com/topotal/waroomctl/internal/clientutil"
)

type globalOptions struct {
	output string
}

var globals globalOptions

// factory holds the connection flags and resolves settings for every verb.
var factory = &clientutil.Factory{}

// Set by GoReleaser via -ldflags.
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "waroomctl",
	Short: "waroomctl controls Waroom resources from the command line",
	Long: `waroomctl is a kubectl-like CLI for the Waroom API.

Connection settings are resolved as flag > environment variable > current
context > default:

  base URL  --base-url, $WAROOM_BASE_URL, context base-url
  API key   --api-key, $WAROOM_API_KEY, context api-key-env / api-key-command
  service   -s/--service, context service

Contexts live in ~/.config/waroomctl/config.yaml ($WAROOMCTL_CONFIG) and are
managed with "waroomctl config".

Examples:
  waroomctl get incidents
  waroomctl get incident <uuid> -o yaml
  waroomctl describe postmortem <uuid>
  waroomctl get labels --service my-service
  waroomctl create service my-service
  waroomctl create label my-label --service my-service --color "#ff0000"
  waroomctl edit label my-label --service my-service
  waroomctl edit postmortemdefaulttemplate
  waroomctl describe postmortemdefaulttemplate
  waroomctl delete label my-label --service my-service
  waroomctl create runbookrule --service my-service --pattern "^DB" --priority 10 --runbook my-runbook
  waroomctl delete runbookrule <uuid> --service my-service
  waroomctl get actionitems --incident <incident-uuid>
  waroomctl create actionitem "Fix the alert threshold" --incident <incident-uuid>
  waroomctl delete actionitem <uuid> --incident <incident-uuid>
  waroomctl create runbook my-runbook -f runbook.md
  waroomctl edit runbook my-runbook
  waroomctl describe runbook my-runbook
  waroomctl delete runbook my-runbook
  waroomctl create postmortemtemplate --title "Default" -f template.md
  waroomctl describe postmortemtemplate <uuid>
  waroomctl edit postmortemtemplate <uuid>
  waroomctl delete postmortemtemplate <uuid>
  waroomctl edit incidentdescriptiontemplate
  waroomctl delete incidentdescriptiontemplate
  waroomctl edit architecturecontext --service my-service
  waroomctl describe architecturecontext --service my-service`,
	SilenceUsage: true,
	Version:      version,
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	factory.UserAgent = "waroomctl/" + version

	rootCmd.PersistentFlags().StringVar(&factory.APIKey, "api-key", "", "Waroom API key (default: $"+clientutil.EnvAPIKey+" or the context's API key)")
	rootCmd.PersistentFlags().StringVar(&factory.BaseURL, "base-url", "", "Waroom API base URL (default: $"+clientutil.EnvBaseURL+", the context's base URL or "+waroom.DefaultBaseURL+")")
	rootCmd.PersistentFlags().StringVar(&factory.Context, "context", "", "Name of the context to use (default: current-context)")
	rootCmd.PersistentFlags().StringVarP(&globals.output, "output", "o", "table", "Output format: table|json|yaml")
	rootCmd.PersistentFlags().BoolVar(&factory.Debug, "debug", false, "Dump HTTP requests and responses to stderr")
	_ = rootCmd.RegisterFlagCompletionFunc("context", configcmd.CompleteContextNames(factory))

	rootCmd.AddCommand(configcmd.NewCmd(factory))

	rootCmd.SetVersionTemplate(fmt.Sprintf("waroomctl %s (commit %s, built %s)\n", version, commit, date))
}
