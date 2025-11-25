package cmd

import (
	"github.com/spf13/cobra"
)

var allCmd = &cobra.Command{
	Use:   "all",
	Short: "Display entire portfolio",
	Run: func(cmd *cobra.Command, args []string) {
		aboutCmd.Run(cmd, args)
		skillsCmd.Run(cmd, args)
		experienceCmd.Run(cmd, args)
		contactCmd.Run(cmd, args)
	},
}

func init() {
	rootCmd.AddCommand(allCmd)
}
