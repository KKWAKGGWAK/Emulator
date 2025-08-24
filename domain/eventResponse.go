package domain

type EventResponse struct {
	ResultCode    string `json:"rstCd"`
	ResultMessage string `json:"rstMsg"`
	Mdn           int64  `json:"mdn"`
}

type EventDataResponse struct {
	Id             int64  `json:"id"`
	DeviceUniqueId int64  `json:"deviceUniqueId"`
	Mdn            int64  `json:"mdn"`
	TerminalId     string `json:"tid"`
	MakerId        int    `json:"mid"`
	PacketVersion  int    `json:"pv"`
	DeviceId       int    `json:"did"`
	OTime          string `json:"oTime"`
	CycleCount     int    `json:"cCnt"`
}

type DeviceResultCode struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

var (
	SuccessResultCode = DeviceResultCode{
		Code:    "0000",
		Message: "Success",
	}
) 