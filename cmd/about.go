package cmd

import (
	"fmt"
	"portctl/data"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var aboutCmd = &cobra.Command{
	Use:   "about",
	Short: "Display bio and education",
	Run: func(cmd *cobra.Command, args []string) {
		p := data.GetProfile()

		cTitle := color.New(color.FgCyan, color.Bold)
		cHeader := color.New(color.FgGreen, color.Bold)

		cTitle.Printf("\n%s - %s\n", p.Name, p.Title)
		fmt.Println("--------------------------------------------------")

		cHeader.Println("\n[ Education ]")
		renderEducationTable(p.Education)

		cHeader.Println("\n[ Certifications ]")
		renderCertificationTable(p.Certifications)

		cHeader.Println("\n[ Impressive Experiences ]")
		for _, exp := range p.ImpressiveExperiences {
			fmt.Printf("• %s\n", exp.Title)
		}
		fmt.Println()
	},
}

func init() {
	rootCmd.AddCommand(aboutCmd)
}
