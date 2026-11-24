package cmd

import (
	"runtime/debug"

	"github.com/spf13/cobra"
	"github.com/topotal/waroom-client-go/waroom"
	"github.com/topotal/waroomctl/internal/printer"
)

const clientGoModule = "github.com/topotal/waroom-client-go"

// readBuildInfo is replaced in tests.
var readBuildInfo = debug.ReadBuildInfo

type versionInfo struct {
	ClientVersion         clientVersion `json:"clientVersion"`
	WaroomClientGoVersion string        `json:"waroomClientGoVersion"`
	APISpecVersion        string        `json:"apiSpecVersion"`
}

type clientVersion struct {
	Version   string `json:"version"`
	Commit    string `json:"commit"`
	BuildDate string `json:"buildDate"`
}

// clientGoVersion returns the waroom-client-go version this binary was built
// with: the replacement's version when go.mod replaces it, "(devel)" for a
// local replacement or go.work checkout, and "unknown" without build info.
func clientGoVersion() string {
	bi, ok := readBuildInfo()
	if !ok {
		return "unknown"
	}
	for _, m := range bi.Deps {
		if m.Path != clientGoModule {
			continue
		}
		if m.Replace != nil {
			m = m.Replace
		}
		if m.Version == "" {
			return "(devel)"
		}
		return m.Version
	}
	return "unknown"
}

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the version information",
		Long: "Print the version of waroomctl, the waroom-client-go it was built with, and\n" +
			"the Waroom OpenAPI spec version that waroom-client-go was generated from.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			v := versionInfo{
				ClientVersion:         clientVersion{Version: version, Commit: commit, BuildDate: date},
				WaroomClientGoVersion: clientGoVersion(),
				APISpecVersion:        waroom.APISpecVersion,
			}
			if o := globals.output; o != "" && o != "table" {
				return printer.Print(cmd.OutOrStdout(), o, printer.Table{Raw: v})
			}
			return printer.PrintDescription(cmd.OutOrStdout(), printer.Description{
				{Name: "Client Version", Value: v.ClientVersion.Version},
				{Name: "Commit", Value: v.ClientVersion.Commit},
				{Name: "Build Date", Value: v.ClientVersion.BuildDate},
				{Name: "waroom-client-go Version", Value: v.WaroomClientGoVersion},
				{Name: "API Spec Version", Value: v.APISpecVersion},
			})
		},
	}
}

func init() {
	rootCmd.AddCommand(newVersionCmd())
}
