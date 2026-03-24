package cmd

import (
	"github.com/tinohost/tinohost-agent/server"
	"github.com/spf13/cobra"
)

var RootCmd = &cobra.Command{
	Use: "tinohost-agent",
	RunE: func(cmd *cobra.Command, args []string) error {
		server.Start()
		return nil
	},
}
