package linkedin

import "fmt"

type SearchOptions struct {
	AdvancedTitleFilter     string
	LocationFilter          string
	DescriptionFilter       string
	TypeFilter              string
	AIExperienceLevelFilter string
	AIWorkArrangementFilter string
	DescriptionType         string
	Limit                   int
	Offset                  int
}

type JobPosting struct {
	ID               string   `json:"id"`
	DatePosted       string   `json:"date_posted"` // Keep as string for safety, parse to time.Time in logic
	DateCreated      string   `json:"date_created"`
	DateValidThrough string   `json:"date_validthrough"`
	Title            string   `json:"title"`
	DescriptionText  string   `json:"description_text"`
	Organization     string   `json:"organization"`
	OrganizationURL  string   `json:"organization_url"`
	OrganizationLogo string   `json:"organization_logo"`
	EmploymentType   []string `json:"employment_type"`
	URL              string   `json:"url"`
	ExternalApplyURL string   `json:"external_apply_url"`
	Seniority        string   `json:"seniority"`

	// Complex Nested Objects
	SalaryRaw    *SalaryRaw    `json:"salary_raw,omitempty"`
	LocationsRaw []LocationRaw `json:"locations_raw"`

	// Derived/Computed Location Data
	CitiesDerived    []string `json:"cities_derived"`
	CountiesDerived  []string `json:"counties_derived"`
	RegionsDerived   []string `json:"regions_derived"`
	CountriesDerived []string `json:"countries_derived"`
	LocationsDerived []string `json:"locations_derived"`
	TimezonesDerived []string `json:"timezones_derived"`
	RemoteDerived    bool     `json:"remote_derived"`

	// Organization Details
	LinkedinOrgDetails OrgDetails `json:"-"` // This field handles the flattened linkedin_org_* fields via custom unmarshal or just listing them below

	// Flattened Organization Fields (Mapped directly for simplicity)
	LinkedinOrgName      string `json:"linkedin_org_name"`
	LinkedinOrgEmployees int    `json:"linkedin_org_employees"`
	LinkedinOrgURL       string `json:"linkedin_org_url"`
	LinkedinOrgIndustry  string `json:"linkedin_org_industry"`
	LinkedinOrgSlogan    string `json:"linkedin_org_slogan"`
	LinkedinOrgDesc      string `json:"linkedin_org_description"`
}

// LocationRaw handles the specific coordinate and address structure
type LocationRaw struct {
	Type      string  `json:"@type"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Address   Address `json:"address"`
}

// Address breakdown
type Address struct {
	Type            string `json:"@type"`
	AddressCountry  string `json:"addressCountry"`
	AddressLocality string `json:"addressLocality"` // e.g. San Francisco
	AddressRegion   string `json:"addressRegion"`   // e.g. CA
}

// SalaryRaw handles the monetary structure
type SalaryRaw struct {
	Type     string      `json:"@type"`
	Currency string      `json:"currency"`
	Value    SalaryValue `json:"value"`
}

// SalaryValue handles the min/max values
type SalaryValue struct {
	Type     string  `json:"@type"`
	MinValue float64 `json:"minValue"`
	MaxValue float64 `json:"maxValue"`
	UnitText string  `json:"unitText"` // e.g. YEAR
}

// OrgDetails represents the organization's linkedin profile details
type OrgDetails struct {
	Employees   int      `json:"linkedin_org_employees"`
	URL         string   `json:"linkedin_org_url"`
	Size        string   `json:"linkedin_org_size"` // e.g. "501-1,000 employees"
	Slogan      string   `json:"linkedin_org_slogan"`
	Industry    string   `json:"linkedin_org_industry"`
	Description string   `json:"linkedin_org_description"`
	Type        string   `json:"linkedin_org_type"` // e.g. "Privately Held"
	Specialties []string `json:"linkedin_org_specialties"`
	Slug        string   `json:"linkedin_org_slug"`
}

// Get formatted salary range
func (j JobPosting) GetSalaryRange() string {
	if j.SalaryRaw == nil {
		return "N/A"
	}

	return fmt.Sprintf("%s %.0f - %.0f (%s)",
		j.SalaryRaw.Currency, j.SalaryRaw.Value.MinValue,
		j.SalaryRaw.Value.MaxValue,
		j.SalaryRaw.Value.UnitText,
	)
}
