package domain

const (
	Year       = 2025
	Release    = "R2025A"
	Version    = "v1"
	Type       = "CN"
	Resolution = "1km"
	PathPart   = "1km_ua/constrained"
)

type Country struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type Sex struct {
	Code  string `json:"code"`
	Label string `json:"label"`
}

type AgeGroup struct {
	Code  string `json:"code"`
	Label string `json:"label"`
	Start int    `json:"start"`
	End   int    `json:"end"`
}

var Countries = []Country{
	{Code: "KEN", Name: "Kenya"},
	{Code: "UGA", Name: "Uganda"},
}

var Sexes = []Sex{
	{Code: "t", Label: "Total"},
	{Code: "f", Label: "Female"},
	{Code: "m", Label: "Male"},
}

var AgeGroups = []AgeGroup{
	{Code: "00", Label: "0-11 months", Start: 0, End: 0},
	{Code: "01", Label: "1-4", Start: 1, End: 4},
	{Code: "05", Label: "5-9", Start: 5, End: 9},
	{Code: "10", Label: "10-14", Start: 10, End: 14},
	{Code: "15", Label: "15-19", Start: 15, End: 19},
	{Code: "20", Label: "20-24", Start: 20, End: 24},
	{Code: "25", Label: "25-29", Start: 25, End: 29},
	{Code: "30", Label: "30-34", Start: 30, End: 34},
	{Code: "35", Label: "35-39", Start: 35, End: 39},
	{Code: "40", Label: "40-44", Start: 40, End: 44},
	{Code: "45", Label: "45-49", Start: 45, End: 49},
	{Code: "50", Label: "50-54", Start: 50, End: 54},
	{Code: "55", Label: "55-59", Start: 55, End: 59},
	{Code: "60", Label: "60-64", Start: 60, End: 64},
	{Code: "65", Label: "65-69", Start: 65, End: 69},
	{Code: "70", Label: "70-74", Start: 70, End: 74},
	{Code: "75", Label: "75-79", Start: 75, End: 79},
	{Code: "80", Label: "80-84", Start: 80, End: 84},
	{Code: "85", Label: "85-89", Start: 85, End: 89},
	{Code: "90", Label: "90+", Start: 90, End: -1},
}

func CountryName(code string) string {
	for _, country := range Countries {
		if country.Code == code {
			return country.Name
		}
	}
	return code
}

func SexLabel(code string) string {
	for _, sex := range Sexes {
		if sex.Code == code {
			return sex.Label
		}
	}
	return code
}

func AgeByCode(code string) (AgeGroup, bool) {
	for _, age := range AgeGroups {
		if age.Code == code {
			return age, true
		}
	}
	return AgeGroup{}, false
}

func AgeLabel(code string) string {
	if age, ok := AgeByCode(code); ok {
		return age.Label
	}
	return code
}

func IsChild(age AgeGroup) bool {
	return age.Start < 15
}

func IsWorkingAge(age AgeGroup) bool {
	return age.Start >= 15 && age.Start < 65
}

func IsOlderAdult(age AgeGroup) bool {
	return age.Start >= 65
}

func ValidCountry(code string) bool {
	for _, country := range Countries {
		if country.Code == code {
			return true
		}
	}
	return false
}

func ValidSex(code string) bool {
	for _, sex := range Sexes {
		if sex.Code == code {
			return true
		}
	}
	return false
}

func ValidAge(code string) bool {
	_, ok := AgeByCode(code)
	return ok
}
