package domain

type DeviceToken struct {
	Token     string    `json:"token"`
	DeviceId  int64     `json:"deviceId"`
	Mdn       int64     `json:"mdn"`
	CreatedMs int64     `json:"createdMs"`
	ExPeriod  int64     `json:"exPeriod"`
}

type DeviceTokenRequest struct {
	Mdn         int    `json:"mdn"`
	Tid         string `json:"tid"`
	Mid         int    `json:"mid"`
	Pv          int    `json:"pv"`
	Did         int    `json:"did"`
	DFWVer      string `json:"dFWVer"`
	CompanyCode string `json:"companyCode"`
}
