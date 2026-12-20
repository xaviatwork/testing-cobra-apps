package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

func NewFarewellCmd(opts *globalOptions) *cobra.Command {
	return &cobra.Command{Use: "farewell [name]",
		Short: "Prints a friendly farewell",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			msg := fmt.Sprintf("Goodbye, %s!", args[0])
			if opts.loud {
				msg = strings.ToUpper(msg)
			}
			_, err := fmt.Fprintln(cmd.OutOrStdout(), msg)
			return err
		},
	}
}
