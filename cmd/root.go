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
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/topotal/waroom-client-go/waroom"
)

type globalOptions struct {
	apiKey  string
	baseURL string
	output  string
	debug   bool
}

var globals globalOptions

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

The API key is read from --api-key or the WAROOM_API_KEY environment variable.

Examples:
  waroomctl get incidents
  waroomctl get incident <uuid> -o yaml
  waroomctl get labels --service my-service`,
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
	baseURL := os.Getenv("WAROOM_BASE_URL")
	if baseURL == "" {
		baseURL = waroom.DefaultBaseURL
	}

	rootCmd.PersistentFlags().StringVar(&globals.apiKey, "api-key", "", "Waroom API key (default: $WAROOM_API_KEY)")
	rootCmd.PersistentFlags().StringVar(&globals.baseURL, "base-url", baseURL, "Waroom API base URL ($WAROOM_BASE_URL)")
	rootCmd.PersistentFlags().StringVarP(&globals.output, "output", "o", "table", "Output format: table|json|yaml")
	rootCmd.PersistentFlags().BoolVar(&globals.debug, "debug", false, "Dump HTTP requests and responses to stderr")

	rootCmd.SetVersionTemplate(fmt.Sprintf("waroomctl %s (commit %s, built %s)\n", version, commit, date))
}

func newClient(ctx context.Context) (*waroom.Client, error) {
	opts := []waroom.Option{
		waroom.WithBaseURL(globals.baseURL),
		waroom.WithUserAgent("waroomctl/" + version),
	}
	if globals.apiKey != "" {
		opts = append(opts, waroom.WithAPIKey(globals.apiKey))
	}
	if globals.debug {
		opts = append(opts, waroom.WithRequestDump(), waroom.WithResponseDump())
	}
	return waroom.NewClient(ctx, opts...)
}
