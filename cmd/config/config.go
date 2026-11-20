// Package config implements "waroomctl config", following "kubectl config".
package config

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/topotal/waroomctl/internal/clientutil"
	configfile "github.com/topotal/waroomctl/internal/config"
	"github.com/topotal/waroomctl/internal/printer"
)

// NewCmd returns the "config" command.
func NewCmd(f *clientutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config SUBCOMMAND",
		Short: "Modify waroomctl config files",
		Long: `Modify waroomctl config files using subcommands like "waroomctl config set-context my-context".

The config file is $WAROOMCTL_CONFIG, or ~/.config/waroomctl/config.yaml
($XDG_CONFIG_HOME/waroomctl/config.yaml when XDG_CONFIG_HOME is set).

API keys are never stored in the file. A context names where to read the key
from instead: an environment variable (api-key-env) or a command whose stdout
is the key (api-key-command).`,
	}
	cmd.AddCommand(
		newInitCmd(f),
		newSetContextCmd(f),
		newUseContextCmd(f),
		newGetContextsCmd(f),
		newCurrentContextCmd(f),
		newViewCmd(f),
		newDeleteContextCmd(f),
	)
	return cmd
}

// CompleteContextNames completes context names from the config file.
func CompleteContextNames(f *clientutil.Factory) func(*cobra.Command, []string, string) ([]string, cobra.ShellCompDirective) {
	return func(*cobra.Command, []string, string) ([]string, cobra.ShellCompDirective) {
		cfg, _, err := f.LoadConfig()
		if err != nil {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		return cfg.ContextNames(), cobra.ShellCompDirectiveNoFileComp
	}
}

// completeFirstArgContextName completes a context name for the first
// positional argument only.
func completeFirstArgContextName(f *clientutil.Factory) func(*cobra.Command, []string, string) ([]string, cobra.ShellCompDirective) {
	complete := CompleteContextNames(f)
	return func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		if len(args) > 0 {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		return complete(cmd, args, toComplete)
	}
}

func newInitCmd(f *clientutil.Factory) *cobra.Command {
	var force bool
	cmd := &cobra.Command{
		Use:   "init [--force]",
		Short: "Write a starter config file",
		Long: `Write a starter config file with a "default" context that reads the API key
from $WAROOM_API_KEY. Edit it by hand or with "waroomctl config set-context".

Context fields:
  base-url         Waroom API base URL (scheme and host only)
  api-key-env      Environment variable to read the API key from
  api-key-command  Shell command whose stdout is the API key (exclusive with api-key-env)
  service          Default for -s/--service

"waroomctl config" commands rewrite the whole file, so comments in it are not kept.
An existing config file is left untouched unless --force is given.`,
		Example: `  # Write the starter config file
  waroomctl config init

  # Write it to another path
  WAROOMCTL_CONFIG=./config.yaml waroomctl config init`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			path, err := f.ConfigPath()
			if err != nil {
				return err
			}
			if err := configfile.WriteTemplate(path, force); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Wrote %s.\n", path)
			return nil
		},
	}
	cmd.Flags().BoolVar(&force, "force", false, "Overwrite an existing config file")
	return cmd
}

type setContextOptions struct {
	current       bool
	baseURL       string
	service       string
	apiKeyEnv     string
	apiKeyCommand string
}

func newSetContextCmd(f *clientutil.Factory) *cobra.Command {
	var o setContextOptions
	cmd := &cobra.Command{
		Use:   "set-context [NAME | --current] [--base-url=URL] [--service=SERVICE] [--api-key-env=VAR | --api-key-command=COMMAND]",
		Short: "Set a context entry in the config file",
		Long: `Set a context entry in the config file.

Specifying a name that already exists merges the new fields on top of the
existing values. Set a field to "" to clear it.`,
		Example: `  # Create a context for a local Waroom that reads the API key from an environment variable
  waroomctl config set-context local --base-url http://localhost:3001 --api-key-env WAROOM_API_KEY_LOCAL

  # Read the API key from a password manager
  waroomctl config set-context prod --api-key-command "op read op://<vault>/<item>/api-key"

  # Change the default service of the current context
  waroomctl config set-context --current --service my-service`,
		Args:              cobra.MaximumNArgs(1),
		ValidArgsFunction: completeFirstArgContextName(f),
		RunE: func(cmd *cobra.Command, args []string) error {
			if o.current == (len(args) == 1) {
				return errors.New("specify either a context NAME or --current")
			}
			if cmd.Flags().Changed("api-key-env") && cmd.Flags().Changed("api-key-command") {
				return errors.New("--api-key-env and --api-key-command are mutually exclusive")
			}

			cfg, path, err := f.LoadConfig()
			if err != nil {
				return err
			}
			var name string
			if o.current {
				if cfg.CurrentContext == "" {
					return errors.New("current-context is not set")
				}
				name = cfg.CurrentContext
			} else {
				name = args[0]
			}

			c := cfg.Context(name)
			exists := c != nil
			if !exists {
				if o.current {
					return fmt.Errorf("current-context %q not found in %s", name, path)
				}
				cfg.Contexts = append(cfg.Contexts, configfile.Context{Name: name})
				c = &cfg.Contexts[len(cfg.Contexts)-1]
			}

			if cmd.Flags().Changed("base-url") {
				c.BaseURL = o.baseURL
			}
			if cmd.Flags().Changed("service") {
				c.Service = o.service
			}
			if cmd.Flags().Changed("api-key-env") {
				c.APIKeyEnv = o.apiKeyEnv
				c.APIKeyCommand = ""
			}
			if cmd.Flags().Changed("api-key-command") {
				c.APIKeyCommand = o.apiKeyCommand
				c.APIKeyEnv = ""
			}
			if err := c.Validate(); err != nil {
				return err
			}
			if err := cfg.Save(path); err != nil {
				return err
			}
			if exists {
				fmt.Fprintf(cmd.OutOrStdout(), "Context %q modified.\n", name)
			} else {
				fmt.Fprintf(cmd.OutOrStdout(), "Context %q created.\n", name)
			}
			return nil
		},
	}
	// --base-url shadows the global flag of the same name on this command.
	cmd.Flags().BoolVar(&o.current, "current", false, "Modify the current context")
	cmd.Flags().StringVar(&o.baseURL, "base-url", "", "Waroom API base URL (scheme and host only)")
	cmd.Flags().StringVar(&o.service, "service", "", "Default service for -s/--service")
	cmd.Flags().StringVar(&o.apiKeyEnv, "api-key-env", "", "Environment variable to read the API key from")
	cmd.Flags().StringVar(&o.apiKeyCommand, "api-key-command", "", "Shell command whose stdout is the API key")
	return cmd
}

func newUseContextCmd(f *clientutil.Factory) *cobra.Command {
	return &cobra.Command{
		Use:               "use-context NAME",
		Short:             "Set the current-context in the config file",
		Example:           "  waroomctl config use-context local",
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: completeFirstArgContextName(f),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, path, err := f.LoadConfig()
			if err != nil {
				return err
			}
			if cfg.Context(args[0]) == nil {
				return fmt.Errorf("no context exists with the name %q", args[0])
			}
			cfg.CurrentContext = args[0]
			if err := cfg.Save(path); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Switched to context %q.\n", args[0])
			return nil
		},
	}
}

func newGetContextsCmd(f *clientutil.Factory) *cobra.Command {
	return &cobra.Command{
		Use:               "get-contexts [NAME...]",
		Short:             "Describe one or many contexts",
		ValidArgsFunction: CompleteContextNames(f),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, _, err := f.LoadConfig()
			if err != nil {
				return err
			}
			contexts := cfg.Contexts
			if len(args) > 0 {
				contexts = nil
				for _, name := range args {
					c := cfg.Context(name)
					if c == nil {
						return fmt.Errorf("context %q not found", name)
					}
					contexts = append(contexts, *c)
				}
			}
			if contexts == nil {
				contexts = []configfile.Context{}
			}

			t := printer.Table{Headers: []string{"CURRENT", "NAME", "BASE URL", "SERVICE", "API KEY"}, Raw: contexts}
			for _, c := range contexts {
				current := ""
				if c.Name == cfg.CurrentContext {
					current = "*"
				}
				t.Rows = append(t.Rows, []string{current, c.Name, c.BaseURL, c.Service, apiKeySource(c)})
			}
			return printer.Print(cmd.OutOrStdout(), outputFormat(cmd), t)
		},
	}
}

// apiKeySource describes where a context reads its API key from.
func apiKeySource(c configfile.Context) string {
	switch {
	case c.APIKeyEnv != "":
		return "env:" + c.APIKeyEnv
	case c.APIKeyCommand != "":
		return "command"
	}
	return ""
}

func newCurrentContextCmd(f *clientutil.Factory) *cobra.Command {
	return &cobra.Command{
		Use:   "current-context",
		Short: "Display the current-context",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, _, err := f.LoadConfig()
			if err != nil {
				return err
			}
			if cfg.CurrentContext == "" {
				return errors.New("current-context is not set")
			}
			fmt.Fprintln(cmd.OutOrStdout(), cfg.CurrentContext)
			return nil
		},
	}
}

func newViewCmd(f *clientutil.Factory) *cobra.Command {
	var minify bool
	cmd := &cobra.Command{
		Use:   "view",
		Short: "Display the config file",
		Long: `Display the config file. The output is YAML unless -o json is given.

API keys are never stored in the config file, so they never appear here.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, _, err := f.LoadConfig()
			if err != nil {
				return err
			}
			if minify {
				name := f.Context
				if name == "" {
					name = cfg.CurrentContext
				}
				if name == "" {
					return errors.New("current-context is not set")
				}
				c := cfg.Context(name)
				if c == nil {
					return fmt.Errorf("context %q not found", name)
				}
				cfg = &configfile.Config{CurrentContext: name, Contexts: []configfile.Context{*c}}
			}
			if cfg.Contexts == nil {
				cfg.Contexts = []configfile.Context{}
			}
			format := outputFormat(cmd)
			if format == "" || format == "table" {
				format = "yaml"
			}
			return printer.Print(cmd.OutOrStdout(), format, printer.Table{Raw: cfg})
		},
	}
	cmd.Flags().BoolVar(&minify, "minify", false, "Show only the context in use")
	return cmd
}

func newDeleteContextCmd(f *clientutil.Factory) *cobra.Command {
	return &cobra.Command{
		Use:               "delete-context NAME",
		Short:             "Delete the specified context from the config file",
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: completeFirstArgContextName(f),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, path, err := f.LoadConfig()
			if err != nil {
				return err
			}
			name := args[0]
			if !cfg.DeleteContext(name) {
				return fmt.Errorf("cannot delete context %q, not in %s", name, path)
			}
			removedCurrent := cfg.CurrentContext == name
			if removedCurrent {
				cfg.CurrentContext = ""
			}
			if err := cfg.Save(path); err != nil {
				return err
			}
			if removedCurrent {
				fmt.Fprintln(cmd.ErrOrStderr(), `warning: this removed your active context, use "waroomctl config use-context" to select a different one`)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Deleted context %q from %s.\n", name, path)
			return nil
		},
	}
}

// outputFormat reads the global -o/--output flag.
func outputFormat(cmd *cobra.Command) string {
	format, _ := cmd.Flags().GetString("output")
	return format
}
