package service

import (
	"emulator/domain"
	"log"
	"time"
)

type CycleInfoService struct{}

func NewCycleInfoService() *CycleInfoService {
	return &CycleInfoService{}
}

func (s *CycleInfoService) SaveCycleInfo(cycleInfoList []domain.CycleInfo) {
	start := time.Now()
	
	// Simulate bulk insert operation
	// In a real implementation, this would call a repository
	log.Printf("Saving %d cycle info records", len(cycleInfoList))
	
	// Simulate some processing time
	time.Sleep(10 * time.Millisecond)
	
	end := time.Now()
	duration := end.Sub(start)
	
	log.Printf("DB 저장 소요 시간: %d ms", duration.Milliseconds())
}

func (s *CycleInfoService) ConvertRequestToCycleInfo(request domain.CycleEventRequest, deviceToken domain.DeviceToken) []domain.CycleInfo {
	var cycleInfoList []domain.CycleInfo
	
	for _, req := range request.CycleInfoList {
		cycleInfo := domain.CycleInfo{
			Mdn:          deviceToken.Mdn,
			Sec:          req.Sec,
			GpsCondition: req.GpsCondition,
			Latitude:     req.Latitude,
			Longitude:    req.Longitude,
			Angle:        req.Angle,
			Speed:        req.Speed,
			Sum:          req.Sum,
			Battery:      req.Battery,
		}
		cycleInfoList = append(cycleInfoList, cycleInfo)
	}
	
	return cycleInfoList
} 