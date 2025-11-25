package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "portctl",
	Short: "A DevOps Portfolio CLI",
	Long: `portctl is a CLI tool that displays the professional portfolio of a DevOps Engineer.
It includes information about education, experience, skills, and projects.`,
	Run: func(cmd *cobra.Command, args []string) {
		StartTUI()
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
