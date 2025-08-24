package domain

import (
	"encoding/json"
	"time"
)

type CycleEvent struct {
	Id             int64       `json:"id,omitempty"`
	DeviceUniqueId int64       `json:"deviceUniqueId,omitempty"`
	Mdn            int64       `json:"mdn"`
	TerminalId     string      `json:"tid"`
	MakerId        int         `json:"mid"`
	PacketVersion  int         `json:"pv"`
	DeviceId       int         `json:"did"`
	OTime          time.Time   `json:"oTime"`
	CycleCount     int         `json:"cCnt"`
	CycleInfoList  []CycleInfo `json:"cList,omitempty"`
}

type CycleEventRequest struct {
	Mdn           int64              `json:"mdn" validate:"required"`
	TerminalId    string             `json:"tid" validate:"required"`
	MakerId       int                `json:"mid" validate:"required"`
	PacketVersion int                `json:"pv" validate:"required,min=0,max=65535"`
	DeviceId      int                `json:"did" validate:"required"`
	OTime         LocalDateTime      `json:"oTime" validate:"required"`
	CycleCount    int                `json:"cCnt" validate:"required"`
	CycleInfoList []CycleInfoRequest `json:"cList" validate:"required,min=1"`
}

type CycleInfoRequest struct {
	Sec         int     `json:"sec" validate:"required,min=0,max=59"`
	GpsCondition string `json:"gcd" validate:"required"`
	Latitude    float64 `json:"lat" validate:"required,min=-90,max=90"`
	Longitude   float64 `json:"lon" validate:"required,min=-180,max=180"`
	Angle       int     `json:"ang" validate:"required,min=0,max=365"`
	Speed       int     `json:"spd" validate:"required,min=0,max=255"`
	Sum         int64   `json:"sum" validate:"required,min=0,max=9999999"`
	Battery     int     `json:"bat" validate:"required,min=0,max=9999"`
}

// LocalDateTime is a custom type that marshals to JSON in LocalDateTime format
type LocalDateTime time.Time

// MarshalJSON implements json.Marshaler interface
func (ldt LocalDateTime) MarshalJSON() ([]byte, error) {
	t := time.Time(ldt)
	// Format as "2025-08-24T20:59:48" (without timezone)
	formatted := t.Format("2006-01-02T15:04:05")
	return json.Marshal(formatted)
}

// UnmarshalJSON implements json.Unmarshaler interface
func (ldt *LocalDateTime) UnmarshalJSON(data []byte) error {
	var timeStr string
	if err := json.Unmarshal(data, &timeStr); err != nil {
		return err
	}
	
	t, err := time.Parse("2006-01-02T15:04:05", timeStr)
	if err != nil {
		return err
	}
	
	*ldt = LocalDateTime(t)
	return nil
}

// ToTime converts LocalDateTime back to time.Time
func (ldt LocalDateTime) ToTime() time.Time {
	return time.Time(ldt)
}
