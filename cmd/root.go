package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

func NewRootCmd() *cobra.Command {
	var loud bool

	cmd := &cobra.Command{
		Use:   "greeter [name]",
		Short: "Prints a friendly greeting",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			msg := fmt.Sprintf("Hello, %s!", args[0])
			if loud {
				msg = strings.ToUpper(msg)
			}
			_, err := fmt.Fprintln(cmd.OutOrStdout(), msg)
			return err
		},
	}

	cmd.Flags().BoolVarP(&loud, "loud", "l", false, "shout the greet (in uppercase)")
	return cmd
}
