package service

import (
	"emulator/domain"
	"log"
)

type EventService struct{}

func NewEventService() *EventService {
	return &EventService{}
}

func (s *EventService) SaveCycleEvent(cycleEvent domain.CycleEvent) domain.CycleEvent {
	// Simulate saving to database
	log.Printf("Saving cycle event for MDN: %d", cycleEvent.Mdn)
	
	// In a real implementation, this would call a repository
	// For now, we'll just return the event with a simulated ID
	cycleEvent.Id = 1 // Simulated ID
	
	return cycleEvent
}

func (s *EventService) GetList() []domain.CycleEvent {
	// Simulate retrieving events from database
	log.Println("Retrieving cycle events list")
	
	// Return empty list for now
	// In a real implementation, this would call a repository
	return []domain.CycleEvent{}
}

func (s *EventService) ValidateMdnMatch(eventMdn int64, deviceTokenMdn int64) bool {
	return eventMdn == deviceTokenMdn
} 