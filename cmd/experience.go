package cmd

import (
	"portctl/data"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var experienceCmd = &cobra.Command{
	Use:   "experience",
	Short: "Display work experience and projects",
	Run: func(cmd *cobra.Command, args []string) {
		p := data.GetProfile()

		cHeader := color.New(color.FgMagenta, color.Bold)

		cHeader.Println("\n[ Work Experience ]")
		renderExperienceTable(p.Experience)

		cHeader.Println("\n[ Projects ]")
		renderProjectTable(p.Projects)
	},
}

func init() {
	rootCmd.AddCommand(experienceCmd)
}
