package main

import (
	"encoding/json"
	"math/rand"
	"net/http"
	"os"
)

type TemperatureResponse struct {
	SensorID    string `json:"sensorId"`
	Location    string `json:"location"`
	Temperature int    `json:"temperature"`
	Unit        string `json:"unit"`
}

func main() {

	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	http.HandleFunc("/temperature", func(w http.ResponseWriter, r *http.Request) {
		location := r.URL.Query().Get("location")
		sensorID := r.URL.Query().Get("sensorId")

		if location == "" {
			switch sensorID {
			case "1":
				location = "Living Room"
			case "2":
				location = "Bedroom"
			case "3":
				location = "Kitchen"
			default:
				location = "Unknown"
			}
		}

		if sensorID == "" {
			switch location {
			case "Living Room":
				sensorID = "1"
			case "Bedroom":
				sensorID = "2"
			case "Kitchen":
				sensorID = "3"
			default:
				sensorID = "0"
			}
		}

		temp := 18 + rand.Intn(16)

		resp := TemperatureResponse{
			SensorID:    sensorID,
			Location:    location,
			Temperature: temp,
			Unit:        "C",
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	})

	http.ListenAndServe(":"+port, nil)
}
