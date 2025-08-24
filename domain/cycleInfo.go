package domain

type CycleInfo struct {
	Id           int64   `json:"id,omitempty"`
	Mdn          int64   `json:"mdn"`
	Sec          int     `json:"sec"`
	GpsCondition string  `json:"gcd"`
	Latitude     float64 `json:"lat"`
	Longitude    float64 `json:"lon"`
	Angle        int     `json:"ang"`
	Speed        int     `json:"spd"`
	Sum          int64   `json:"sum"`
	Battery      int     `json:"bat"`
}
