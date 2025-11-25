package cmd

import (
	"fmt"
	"portctl/data"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var skillsCmd = &cobra.Command{
	Use:   "skills",
	Short: "Display technical skills",
	Run: func(cmd *cobra.Command, args []string) {
		p := data.GetProfile()

		cHeader := color.New(color.FgBlue, color.Bold)

		cHeader.Println("\n[ Technical Skills ]")
		renderSkillTable(p.Skills)
		fmt.Println()
	},
}

func init() {
	rootCmd.AddCommand(skillsCmd)
}
