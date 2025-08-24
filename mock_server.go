package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

// Mock server to simulate the Java Spring Boot endpoints

type MockDeviceTokenResponse struct {
	Token string `json:"token"`
}

type MockEventResponse struct {
	RstCd  string `json:"rstCd"`
	RstMsg string `json:"rstMsg"`
	Mdn    int64  `json:"mdn"`
}

type MockControlInfoResponse struct {
	GeofenceControlInfoResponseList []MockGeofenceControlInfo `json:"geofenceControlInfoResponseList"`
}

type MockGeofenceControlInfo struct {
	GeofenceGroupId int     `json:"geofenceGroupId"`
	GeofencePointId int     `json:"geofencePointId"`
	Latitude        float64 `json:"latitude"`
	Longitude       float64 `json:"longitude"`
	GeofenceRange   int     `json:"geofenceRange"`
}

func main() {
	http.HandleFunc("/api/devices/token", handleTokenRequest)
	http.HandleFunc("/api/devices/get-set-info", handleControlInfoRequest)
	http.HandleFunc("/api/events/cycle-info", handleCycleInfoRequest)
	http.HandleFunc("/api/events/on-off/on", handleOnOffEvent)
	http.HandleFunc("/api/events/on-off/off", handleOnOffEvent)
	http.HandleFunc("/api/events/geofences", handleGeofenceEvent)

	fmt.Println("Mock server starting on :8080")
	fmt.Println("Mock adapter server starting on :8080")
	
	// Start API server
	go func() {
		log.Fatal(http.ListenAndServe(":8080", nil))
	}()
	
	// Start adapter server
	go func() {
		log.Fatal(http.ListenAndServe(":8080", nil))
	}()
	
	// Keep main thread alive
	select {}
}

func handleTokenRequest(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	response := MockDeviceTokenResponse{
		Token: "mock-token-12345",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
	fmt.Println("Token request handled")
}

func handleControlInfoRequest(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	response := MockControlInfoResponse{
		GeofenceControlInfoResponseList: []MockGeofenceControlInfo{
			{
				GeofenceGroupId: 1,
				GeofencePointId: 1,
				Latitude:        37.5665,
				Longitude:       126.978,
				GeofenceRange:   1000,
			},
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
	fmt.Println("Control info request handled")
}

func handleCycleInfoRequest(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse the request body to log it
	var requestBody map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&requestBody); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	fmt.Printf("Cycle info request received: %+v\n", requestBody)

	response := MockEventResponse{
		RstCd:  "0000",
		RstMsg: "Success",
		Mdn:    1,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
	fmt.Println("Cycle info request handled successfully")
}

func handleOnOffEvent(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse the request body to log it
	var requestBody map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&requestBody); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	fmt.Printf("On/Off event request received: %+v\n", requestBody)

	response := MockEventResponse{
		RstCd:  "0000",
		RstMsg: "Success",
		Mdn:    1,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
	fmt.Println("On/Off event request handled successfully")
}

func handleGeofenceEvent(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse the request body to log it
	var requestBody map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&requestBody); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	fmt.Printf("Geofence event request received: %+v\n", requestBody)

	response := MockEventResponse{
		RstCd:  "0000",
		RstMsg: "Success",
		Mdn:    1,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
	fmt.Println("Geofence event request handled successfully")
} 