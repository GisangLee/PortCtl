package data

// Profile represents the entire portfolio.
type Profile struct {
	Name                  string
	Title                 string
	Contact               Contact
	Education             []Education
	Certifications        []Certification
	Experience            []Experience
	Projects              []Project
	Skills                []Skill
	ImpressiveExperiences []ImpressiveExperience // Changed from Impressive []string
}

type Contact struct {
	Phone  string
	Email  string
	Notion string
	Blog   string
}

type Education struct {
	Institution string
	Degree      string
	Period      string
	Description string
}

type Certification struct {
	Name   string
	Issuer string
	Date   string
}

type Experience struct {
	Company     string
	Role        string
	Period      string
	Description []string
}

type Project struct {
	Name        string
	Role        string
	Period      string
	Company     string
	Description []string
	TechStack   []string
}

type Skill struct {
	Category string
	Items    []string
}

type ImpressiveExperience struct {
	Title       string
	Situation   string
	Problem     string
	Solution    string
	Improvement string
	Trace       string
	Reason      string
}
