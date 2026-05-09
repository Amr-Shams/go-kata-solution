package main

import (
	"encoding/json"
	"log"
	"strings"
)

type SensorData struct {
	sensorID string
	value    float64
}

func main() {
	const jsonStream = `{"sensor_id":"temp-1","timestamp":123,"readings":[22.1,22.3,22.0],"metadata":{"device":"x"}}`

	dec := json.NewDecoder(strings.NewReader(jsonStream))

	var s SensorData

	// expect start object
	t, err := dec.Token()
	if err != nil {
		log.Fatal(err)
	}
	if t != json.Delim('{') {
		log.Fatal("expected object")
	}

	parseRecord(dec, &s)

	// consume closing '}'
	t, err = dec.Token()
	if err != nil {
		log.Fatal(err)
	}
	if t != json.Delim('}') {
		log.Fatal("expected end object")
	}

	log.Printf("sensor_id=%s value=%f\n", s.sensorID, s.value)
}
func parseRecord(dec *json.Decoder, s *SensorData) {
	for dec.More() {

		keyTok, err := dec.Token()
		if err != nil {
			log.Fatal(err)
		}

		key := keyTok.(string)

		switch key {

		case "sensor_id":
			v, err := dec.Token()
			if err != nil {
				log.Fatal(err)
			}
			s.sensorID = v.(string)

		case "readings":
			// expect '['
			t, err := dec.Token()
			if err != nil {
				log.Fatal(err)
			}
			if t != json.Delim('[') {
				log.Fatal("expected [")
			}

			// first value only
			if dec.More() {
				v, err := dec.Token()
				if err != nil {
					log.Fatal(err)
				}
				s.value = v.(float64)
			}
			// skip rest of array
			for dec.More() {
				skipValue(dec)
			}
			dec.Token() // consume ']'

		default:
			// skip ANY value safely
			skipValue(dec)
		}
	}
}

func skipValue(dec *json.Decoder) {
	t, err := dec.Token()
	if err != nil {
		log.Fatal(err)
	}

	switch t {
	case json.Delim('{'):
		for dec.More() {
			dec.Token()
			skipValue(dec)
		}
		dec.Token()

	case json.Delim('['):
		for dec.More() {
			skipValue(dec)
		}
		dec.Token()

	default:
		// primitive already consumed
	}
}
