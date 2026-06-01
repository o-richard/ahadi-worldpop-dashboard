package pipeline

import "time"

type Zone struct {
	ID      int    `json:"zone_id"`
	Country string `json:"country"`
	GID     string `json:"gid"`
	Name    string `json:"name"`
	Parent  string `json:"parent"`
}

type NationalRecord struct {
	Country    string  `json:"country"`
	Sex        string  `json:"sex"`
	Age        string  `json:"age"`
	Population float64 `json:"population"`
}

type DistrictRecord struct {
	Country    string  `json:"country"`
	ZoneID     int     `json:"zone_id"`
	GID        string  `json:"gid"`
	Name       string  `json:"name"`
	Parent     string  `json:"parent"`
	Sex        string  `json:"sex"`
	Age        string  `json:"age"`
	Population float64 `json:"population"`
}

type ProcessedDataset struct {
	GeneratedAt time.Time        `json:"generated_at"`
	Source      SourceMetadata   `json:"source"`
	Options     DatasetOptions   `json:"options"`
	Zones       []Zone           `json:"zones"`
	National    []NationalRecord `json:"national"`
	Districts   []DistrictRecord `json:"districts"`
}

type SourceMetadata struct {
	Year       int      `json:"year"`
	Release    string   `json:"release"`
	Version    string   `json:"version"`
	Resolution string   `json:"resolution"`
	Countries  []string `json:"countries"`
}

type DatasetOptions struct {
	Countries []CodeLabel `json:"countries"`
	Sexes     []CodeLabel `json:"sexes"`
	Ages      []AgeOption `json:"ages"`
}

type CodeLabel struct {
	Code  string `json:"code"`
	Label string `json:"label"`
}

type AgeOption struct {
	Code  string `json:"code"`
	Label string `json:"label"`
	Start int    `json:"start"`
	End   int    `json:"end"`
}
