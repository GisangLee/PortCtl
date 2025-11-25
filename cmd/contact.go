package cmd

import (
	"fmt"
	"portctl/data"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var contactCmd = &cobra.Command{
	Use:   "contact",
	Short: "Display contact information",
	Run: func(cmd *cobra.Command, args []string) {
		p := data.GetProfile()

		cHeader := color.New(color.FgYellow, color.Bold)

		cHeader.Println("\n[ Contact Information ]")
		fmt.Printf("📞 Phone: %s\n", p.Contact.Phone)
		fmt.Printf("📧 Email: %s\n", p.Contact.Email)
		fmt.Printf("🔗 Blog : %s\n", p.Contact.Blog)
		fmt.Printf("📝 Notion : %s\n", p.Contact.Notion)
		fmt.Println()
	},
}

func init() {
	rootCmd.AddCommand(contactCmd)
}
