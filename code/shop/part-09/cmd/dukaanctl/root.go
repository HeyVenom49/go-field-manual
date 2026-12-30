package main

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/you/dukaan/auth"
)

// newRootCmd builds the command tree. Everything comes from d, so a test
// can run any command without a database or a terminal.
func newRootCmd(d *deps) *cobra.Command {
	root := &cobra.Command{
		Use:   "dukaanctl",
		Short: "Admin tool for the dukaan shop",
		// We print errors and usage ourselves, to the right stream, in run.
		SilenceErrors: true,
		SilenceUsage:  true,
		Args:          noArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return usageError{errors.New("say which command to run")}
		},
	}
	root.SetIn(d.stdin)
	root.SetOut(d.stdout) // --help is asked for, so it goes to stdout
	root.SetErr(d.stderr)
	root.SetFlagErrorFunc(func(_ *cobra.Command, err error) error { return usageError{err} })
	root.AddCommand(usersCmd(d), migrateCmd(d))
	root.AddCommand(productsCmd(d)) // Topic 51
	return root
}

// noArgs refuses anything that isn't a known command.
func noArgs(cmd *cobra.Command, args []string) error {
	if len(args) > 0 {
		return usageError{fmt.Errorf("unknown command %q", args[0])}
	}
	return nil
}

// exactArgs is cobra.ExactArgs, but a wrong count is a usage error.
func exactArgs(n int) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if err := cobra.ExactArgs(n)(cmd, args); err != nil {
			return usageError{err}
		}
		return nil
	}
}

func usersCmd(d *deps) *cobra.Command {
	users := &cobra.Command{Use: "users", Short: "Manage accounts", Args: noArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return usageError{errors.New("say what to do with users")}
		}}
	users.AddCommand(&cobra.Command{
		Use:   "promote EMAIL",
		Short: "Make an account an admin",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			email, err := auth.NormalizeEmail(args[0])
			if err != nil {
				return usageError{err}
			}
			store, closeStore, err := d.open(cmd.Context())
			if err != nil {
				return err
			}
			defer closeStore()
			if err := store.SetAdmin(cmd.Context(), email, true); errors.Is(err, auth.ErrNoUser) {
				return errors.New("no account with that email; sign up first")
			} else if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s is now an admin\n", email)
			return nil
		},
	})
	return users
}

func migrateCmd(d *deps) *cobra.Command {
	return &cobra.Command{
		Use:   "migrate",
		Short: "Bring the database's tables up to date",
		Args:  exactArgs(0),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := d.migrate(cmd.Context()); err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), "database is up to date")
			return nil
		},
	}
}
