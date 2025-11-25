package cmd

import (
	"fmt"
	"portctl/data"
	"strings"

	"github.com/olekukonko/tablewriter"
)

// renderTableString creates and renders a table to a string.
func renderTableString(header []string, rows [][]string) string {
	var buf strings.Builder
	table := tablewriter.NewWriter(&buf)
	table.SetHeader(header)
	table.SetAutoWrapText(false)
	table.SetAutoFormatHeaders(true)
	table.SetHeaderAlignment(tablewriter.ALIGN_LEFT)
	table.SetAlignment(tablewriter.ALIGN_LEFT)
	table.SetCenterSeparator("")
	table.SetColumnSeparator("")
	table.SetRowSeparator("")
	table.SetHeaderLine(false)
	table.SetBorder(false)
	table.SetTablePadding("\t") // pad with tabs
	table.SetNoWhiteSpace(true)
	table.AppendBulk(rows)
	table.Render()
	return buf.String()
}

func getEducationTable(educations []data.Education) string {
	header := []string{"Institution", "Degree", "Period", "Description"}
	var rows [][]string
	for _, edu := range educations {
		rows = append(rows, []string{edu.Institution, edu.Degree, edu.Period, edu.Description})
	}
	return renderTableString(header, rows)
}

func getCertificationTable(certs []data.Certification) string {
	header := []string{"Name", "Issuer", "Date"}
	var rows [][]string
	for _, cert := range certs {
		rows = append(rows, []string{cert.Name, cert.Issuer, cert.Date})
	}
	return renderTableString(header, rows)
}

func getExperienceTable(experiences []data.Experience, termWidth int) string {
	header := []string{"Company", "Role", "Period", "Description"}
	var rows [][]string
	for _, exp := range experiences {
		desc := ""
		for i, d := range exp.Description {
			if i > 0 {
				desc += "\n"
			}
			desc += "• " + d
		}
		rows = append(rows, []string{exp.Company, exp.Role, exp.Period, desc})
	}

	// Calculate column width based on terminal width
	colWidth := 50
	if termWidth > 150 {
		colWidth = 80
	} else if termWidth > 100 {
		colWidth = 60
	} else if termWidth < 80 {
		colWidth = 30
	}

	var buf strings.Builder
	table := tablewriter.NewWriter(&buf)
	table.SetHeader(header)
	table.SetAutoWrapText(true)
	table.SetReflowDuringAutoWrap(false)
	table.SetColWidth(colWidth)
	table.SetRowLine(true)
	table.SetHeaderAlignment(tablewriter.ALIGN_LEFT)
	table.SetAlignment(tablewriter.ALIGN_LEFT)
	table.AppendBulk(rows)
	table.Render()
	return buf.String()
}

func getProjectTable(projects []data.Project, termWidth int) string {
	header := []string{"Company", "Project", "Role", "Tech Stack", "Description"}
	var rows [][]string
	for _, proj := range projects {
		techStack := ""
		for i, t := range proj.TechStack {
			if i > 0 {
				techStack += ", "
			}
			techStack += t
		}
		desc := ""
		for i, d := range proj.Description {
			if i > 0 {
				desc += "\n"
			}
			desc += "• " + d
		}
		rows = append(rows, []string{proj.Company, proj.Name, proj.Role, techStack, desc})
	}

	// Calculate column width based on terminal width
	colWidth := 50
	if termWidth > 150 {
		colWidth = 80
	} else if termWidth > 100 {
		colWidth = 60
	} else if termWidth < 80 {
		colWidth = 30
	}

	var buf strings.Builder
	table := tablewriter.NewWriter(&buf)
	table.SetHeader(header)
	table.SetAutoWrapText(true)
	table.SetReflowDuringAutoWrap(false)
	table.SetColWidth(colWidth)
	table.SetRowLine(true)
	table.SetHeaderAlignment(tablewriter.ALIGN_LEFT)
	table.SetAlignment(tablewriter.ALIGN_LEFT)
	table.AppendBulk(rows)
	table.Render()
	return buf.String()
}

func getSkillTable(skills []data.Skill) string {
	header := []string{"Category", "Items"}
	var rows [][]string
	for _, skill := range skills {
		items := ""
		for i, item := range skill.Items {
			if i > 0 {
				items += ", "
			}
			items += item
		}
		rows = append(rows, []string{skill.Category, items})
	}
	return renderTableString(header, rows)
}

// Wrapper functions for other commands that expect stdout output
func renderEducationTable(educations []data.Education) {
	fmt.Println(getEducationTable(educations))
}

func renderCertificationTable(certs []data.Certification) {
	fmt.Println(getCertificationTable(certs))
}

func renderExperienceTable(experiences []data.Experience) {
	fmt.Println(getExperienceTable(experiences, 120))
}

func renderProjectTable(projects []data.Project) {
	fmt.Println(getProjectTable(projects, 120))
}

func renderSkillTable(skills []data.Skill) {
	fmt.Println(getSkillTable(skills))
}
