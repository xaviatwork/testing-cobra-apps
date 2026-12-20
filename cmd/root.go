package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

type globalOptions struct {
	loud bool
}

func NewRootCmd() *cobra.Command {
	opts := &globalOptions{}

	cmd := &cobra.Command{
		Use:   "greeter [name]",
		Short: "Prints a friendly greeting",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			msg := fmt.Sprintf("Hello, %s!", args[0])
			if opts.loud {
				msg = strings.ToUpper(msg)
			}
			_, err := fmt.Fprintln(cmd.OutOrStdout(), msg)
			return err
		},
	}

	cmd.PersistentFlags().BoolVarP(&opts.loud, "loud", "l", false, "shout the greet (in uppercase)")
	// Add subcommands
	cmd.AddCommand(NewFarewellCmd(opts))
	return cmd
}
