// The same command tree with Cobra, the library behind kubectl, hugo and
// gh. It adds nested subcommands, POSIX flags (--long and -s), persistent
// flags shared by subcommands, generated help and shell completion.
// Here the commands print instead of calling the API, to show the parsing.
package main

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

func newRoot() *cobra.Command {
	var server string
	root := &cobra.Command{
		Use:           "linkctl",
		Short:         "Command-line client for the link shortener",
		SilenceUsage:  true, // don't dump usage on every runtime error
		SilenceErrors: true, // we print errors ourselves
	}
	// Persistent flags are inherited by every subcommand.
	root.PersistentFlags().StringVarP(&server, "server", "s", "http://localhost:8080", "API address")

	var alias string
	var asJSON bool
	shorten := &cobra.Command{
		Use:     "shorten URL",
		Short:   "Shorten a URL",
		Aliases: []string{"s"},
		Args:    cobra.ExactArgs(1), // validation Cobra does for you
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Fprintf(cmd.OutOrStdout(), "POST %s/api/links url=%s alias=%q json=%v\n", server, args[0], alias, asJSON)
			return nil
		},
	}
	shorten.Flags().StringVarP(&alias, "alias", "a", "", "custom short code")
	shorten.Flags().BoolVar(&asJSON, "json", false, "print JSON")

	stats := &cobra.Command{
		Use:   "stats CODE",
		Short: "Show a link's target and hit count",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if args[0] == "nope" {
				return fmt.Errorf("no link with that code (HTTP 404)")
			}
			fmt.Fprintf(cmd.OutOrStdout(), "GET %s/api/links/%s\n", server, args[0])
			return nil
		},
	}
	root.AddCommand(shorten, stats)
	return root
}

func main() {
	for _, line := range []string{
		"linkctl shorten https://go.dev",
		"linkctl -s http://api.internal s -a launch --json https://example.com",
		"linkctl stats --server=http://staging:8080 Abc2345",
		"linkctl stats nope",
		"linkctl stats",
		"linkctl frobnicate",
		"linkctl shorten --help",
	} {
		root := newRoot()
		var out bytes.Buffer
		root.SetOut(&out)
		root.SetErr(&out)
		root.SetArgs(strings.Fields(line)[1:])
		fmt.Println("$", line)
		if err := root.Execute(); err != nil {
			fmt.Fprintln(&out, "Error:", err)
		}
		fmt.Print(indent(out.String()))
	}
}

func indent(s string) string {
	var b strings.Builder
	for line := range strings.Lines(s) {
		if strings.TrimSpace(line) != "" {
			b.WriteString("  ")
		}
		b.WriteString(line)
	}
	return b.String()
}
