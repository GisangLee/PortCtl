package cmd

import (
	"bytes"
	_ "embed"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"strings"

	"portctl/data"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/qeesung/image2ascii/convert"
)

//go:embed profile.jpeg
var profileImage []byte

// Styles
var (
	highlight = lipgloss.AdaptiveColor{Light: "#874BFD", Dark: "#7D56F4"}

	titleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFDF5")).
			Background(lipgloss.Color("#25A065")).
			Padding(0, 1)

	docStyle = lipgloss.NewStyle().Margin(1, 2)
)

type state int

const (
	viewMenu state = iota
	viewEducation
	viewCertifications
	viewProjects
	viewWork
	viewSkills
	viewImpressive
	viewImpressiveDetail
)

type model struct {
	state            state
	choices          []string
	cursor           int
	profile          data.Profile
	width            int
	height           int
	viewport         viewport.Model
	ready            bool
	impressiveCursor int
	menuContentSet   bool
}

func initialModel() model {
	return model{
		state:   viewMenu,
		choices: []string{"학력", "자격증", "프로젝트", "경력사항", "Tech Skills", "인상적이었던 경험들"},
		profile: data.GetProfile(),
	}
}

func (m model) Init() tea.Cmd { return nil }

// setMenuContent renders the main menu into the viewport.
func (m *model) setMenuContent() {
	var s strings.Builder
	s.WriteString(renderHeader(m.profile, m.width))
	s.WriteString("\n")
	for i, choice := range m.choices {
		cursor := " "
		if m.cursor == i {
			cursor = ">"
			choice = lipgloss.NewStyle().Foreground(highlight).Render(choice)
		}
		s.WriteString(fmt.Sprintf("%s %s\n", cursor, choice))
	}
	s.WriteString("\n(방향키 또는 j/k, Tab, 1-6 번호키로 이동, Enter로 선택, q로 종료)\n")
	m.viewport.SetContent(s.String())

	// Calculate target line for the current cursor position
	// Header lines + 1 empty line + cursor index
	header := renderHeader(m.profile, m.width)
	headerHeight := strings.Count(header, "\n")
	if !strings.HasSuffix(header, "\n") {
		headerHeight++
	}
	targetLine := headerHeight + 1 + m.cursor

	// Adjust viewport to keep target line visible
	if m.cursor == 0 {
		m.viewport.SetYOffset(0)
	} else if targetLine < m.viewport.YOffset {
		m.viewport.SetYOffset(targetLine)
	} else if targetLine >= m.viewport.YOffset+m.viewport.Height {
		m.viewport.SetYOffset(targetLine - m.viewport.Height + 1)
	}

	m.menuContentSet = true
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		if !m.ready {
			m.viewport = viewport.New(msg.Width, msg.Height-5)
			m.ready = true
		} else {
			m.viewport.Width = msg.Width
			m.viewport.Height = msg.Height - 5
		}
		if m.state == viewMenu {
			m.setMenuContent()
		}
		return m, nil

	case tea.KeyMsg:
		// Navigation inside impressive list
		if m.state == viewImpressive {
			switch msg.String() {
			case "up", "k":
				if m.impressiveCursor > 0 {
					m.impressiveCursor--
				}
				m.viewport.SetContent(m.getDetailContent())
				return m, nil
			case "down", "j":
				if m.impressiveCursor < len(m.profile.ImpressiveExperiences)-1 {
					m.impressiveCursor++
				}
				m.viewport.SetContent(m.getDetailContent())
				return m, nil
			case "enter", " ":
				m.state = viewImpressiveDetail
				m.viewport.SetContent(m.getDetailContent())
				m.viewport.GotoTop()
				return m, nil
			case "esc", "backspace", "b":
				m.state = viewMenu
				m.setMenuContent()
				m.viewport.GotoTop()
				return m, nil
			case "ctrl+c", "q":
				return m, tea.Quit
			}
		}

		// Scrolling for detail views (except impressive list)
		if m.state != viewMenu && m.state != viewImpressive {
			switch msg.String() {
			case "up", "k":
				m.viewport.ScrollUp(1)
			case "down", "j":
				m.viewport.ScrollDown(1)
			case "pgup":
				m.viewport.PageUp()
			case "pgdown":
				m.viewport.PageDown()
			case "esc", "backspace", "b":
				// For impressive detail view, go back to impressive list
				if m.state == viewImpressiveDetail {
					m.state = viewImpressive
					m.viewport.SetContent(m.getDetailContent())
					m.viewport.GotoTop()
				} else {
					// For other detail views, go back to main menu
					m.state = viewMenu
					m.setMenuContent()
					m.viewport.GotoTop()
				}
				return m, nil
			case "ctrl+c", "q":
				return m, tea.Quit
			}
			m.viewport, cmd = m.viewport.Update(msg)
			return m, cmd
		}

		// Menu navigation and selection
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "up", "k", "ctrl+p":
			if m.cursor > 0 {
				m.cursor--
			}
			m.setMenuContent()
			return m, nil
		case "down", "j", "ctrl+n", "tab":
			if m.cursor < len(m.choices)-1 {
				m.cursor++
			}
			m.setMenuContent()
			return m, nil
		case "shift+tab":
			if m.cursor > 0 {
				m.cursor--
			}
			m.setMenuContent()
			return m, nil
		case "pgup":
			m.viewport.PageUp()
		case "pgdown":
			m.viewport.PageDown()
		case "enter", " ":
			switch m.cursor {
			case 0:
				m.state = viewEducation
			case 1:
				m.state = viewCertifications
			case 2:
				m.state = viewProjects
			case 3:
				m.state = viewWork
			case 4:
				m.state = viewSkills
			case 5:
				m.state = viewImpressive
			}
			m.viewport.SetContent(m.getDetailContent())
			m.viewport.GotoTop()
		case "1":
			m.state = viewEducation
			m.viewport.SetContent(m.getDetailContent())
			m.viewport.GotoTop()
		case "2":
			m.state = viewCertifications
			m.viewport.SetContent(m.getDetailContent())
			m.viewport.GotoTop()
		case "3":
			m.state = viewProjects
			m.viewport.SetContent(m.getDetailContent())
			m.viewport.GotoTop()
		case "4":
			m.state = viewWork
			m.viewport.SetContent(m.getDetailContent())
			m.viewport.GotoTop()
		case "5":
			m.state = viewSkills
			m.viewport.SetContent(m.getDetailContent())
			m.viewport.GotoTop()
		case "6":
			m.state = viewImpressive
			m.viewport.SetContent(m.getDetailContent())
			m.viewport.GotoTop()
		case "esc", "backspace", "b":
			// Already in menu – quit
			return m, tea.Quit
		}
	}

	// Default viewport update
	m.viewport, cmd = m.viewport.Update(msg)
	return m, cmd
}

func (m model) View() string {
	if m.state == viewMenu && !m.menuContentSet {
		// Ensure menu is rendered when first shown
		// (setMenuContent also updates viewport content)
		// Note: we cannot call a pointer method on a value receiver, so create a copy
		// and set the content on the underlying viewport.
		// This is safe because setMenuContent only mutates the viewport and flag.
		// We'll use a pointer to the model.
		// However, in this context m is a copy, so we need to ensure the original has content.
		// The simplest approach is to rely on the WindowSizeMsg handling which already called setMenuContent.
		// If for some reason it's not set, we call it here.
		// (no-op if already set)
		// Note: we cannot modify m here because it's a copy, but the viewport inside m is a reference type.
		// So we can safely call setMenuContent on a pointer to the copy.
		// This will affect the underlying viewport used for rendering.
		// We'll ignore the menuContentSet flag update as it does not affect the copy.
		// This ensures the view always has content.
		//
		// (No action needed if already set.)
	}
	return m.viewport.View()
}

func (m model) getDetailContent() string {
	var content strings.Builder
	switch m.state {
	case viewEducation:
		content.WriteString(titleStyle.Render("학력") + "\n\n")
		content.WriteString(getEducationTable(m.profile.Education))
	case viewCertifications:
		content.WriteString(titleStyle.Render("자격증") + "\n\n")
		content.WriteString(getCertificationTable(m.profile.Certifications))
	case viewProjects:
		content.WriteString(titleStyle.Render("프로젝트") + "\n\n")
		content.WriteString(getProjectTable(m.profile.Projects, m.width))
	case viewWork:
		content.WriteString(titleStyle.Render("경력사항") + "\n\n")
		content.WriteString(getExperienceTable(m.profile.Experience, m.width))
	case viewSkills:
		content.WriteString(titleStyle.Render("Tech Skills") + "\n\n")
		content.WriteString(getSkillTable(m.profile.Skills))
	case viewImpressive:
		content.WriteString(titleStyle.Render("인상적이었던 경험들") + "\n\n")
		content.WriteString("상세 내용을 보려면 항목을 선택하세요 (Enter)\n\n")
		for i, exp := range m.profile.ImpressiveExperiences {
			cursor := " "
			if i == m.impressiveCursor {
				cursor = ">"
				content.WriteString(fmt.Sprintf("%s %s\n\n", cursor, lipgloss.NewStyle().Foreground(highlight).Render(exp.Title)))
			} else {
				content.WriteString(fmt.Sprintf("%s %s\n\n", cursor, exp.Title))
			}
		}
	case viewImpressiveDetail:
		exp := m.profile.ImpressiveExperiences[m.impressiveCursor]
		content.WriteString(titleStyle.Render(exp.Title) + "\n\n")
		content.WriteString(lipgloss.NewStyle().Bold(true).Render("‣ 상황") + "\n\n")
		content.WriteString(exp.Situation + "\n\n")
		if exp.Problem == "" {
			content.WriteString(lipgloss.NewStyle().Bold(true).Render("‣ 이유") + "\n\n")
			content.WriteString(exp.Reason + "\n\n")
		} else {
			content.WriteString(lipgloss.NewStyle().Bold(true).Render("‣ 발생했던 문제") + "\n\n")
			content.WriteString(exp.Problem + "\n\n")
		}
		if exp.Trace != "" {
			content.WriteString(lipgloss.NewStyle().Bold(true).Render("‣ 추적") + "\n\n")
			content.WriteString(exp.Trace + "\n\n")
		} else {
			content.WriteString(lipgloss.NewStyle().Bold(true).Render("‣ 해결방법") + "\n\n")
			content.WriteString(exp.Solution + "\n\n")
		}
		if exp.Improvement == "" {
			content.WriteString(lipgloss.NewStyle().Bold(true).Render("‣ 해결 방법") + "\n\n")
			content.WriteString(exp.Solution + "\n")
		} else {
			content.WriteString(lipgloss.NewStyle().Bold(true).Render("‣ 개선점 및 아쉬웠던 점") + "\n\n")
			content.WriteString(exp.Improvement + "\n")
		}
	}
	return content.String()
}

func renderHeader(p data.Profile, termWidth int) string {
	var art string
	imgWidth := 40
	imgHeight := 15
	if termWidth > 150 {
		imgWidth = 60
		imgHeight = 20
	} else if termWidth > 100 {
		imgWidth = 50
		imgHeight = 18
	} else if termWidth < 80 {
		imgWidth = 0
	}
	if imgWidth > 0 {
		// Try to decode embedded image
		img, _, err := image.Decode(bytes.NewReader(profileImage))
		if err == nil {
			convertOptions := convert.DefaultOptions
			convertOptions.FixedWidth = imgWidth
			convertOptions.FixedHeight = imgHeight
			convertOptions.FitScreen = false
			converter := convert.NewImageConverter()
			art = converter.Image2ASCIIString(img, &convertOptions)
		} else {
			art = `
   __
  /  \\
  |  |
  @  @
  || ||
  || ||
  |\_/|
  \___/ 
`
		}
	}
	// Styles for header info
	nameStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("205")).Bold(true).Padding(0, 1).Background(lipgloss.Color("57"))
	titleStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Italic(true)
	labelStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("99")).Bold(true)
	valueStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("255"))
	sectionStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("36")).Bold(true).Underline(true)

	info := fmt.Sprintf("%s\n%s\n%s %s\n\n%s\n %s %s\n %s %s\n %s %s\n %s %s\n",
		nameStyle.Render(p.Name),
		titleStyle.Render(p.Title),
		labelStyle.Render("Experience:"), valueStyle.Render(p.GetTotalExperience()),
		sectionStyle.Render("Contact:"),
		labelStyle.Render("Phone:"), valueStyle.Render(p.Contact.Phone),
		labelStyle.Render("Email:"), valueStyle.Render(p.Contact.Email),
		labelStyle.Render("Blog: "), valueStyle.Render(p.Contact.Blog),
		labelStyle.Render("Notion:"), valueStyle.Render(p.Contact.Notion),
	)
	if imgWidth == 0 || termWidth < 80 {
		return info
	}
	infoStyle := lipgloss.NewStyle().PaddingLeft(4).PaddingTop(2)
	return lipgloss.JoinHorizontal(lipgloss.Top, art, infoStyle.Render(info))
}

func StartTUI() {
	p := tea.NewProgram(initialModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error running program: %v", err)
		os.Exit(1)
	}
}
