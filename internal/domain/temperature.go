package domain

import "math"

type Temperature struct {
	Celsius    float64 `json:"temp_C"`
	Fahrenheit float64 `json:"temp_F"`
	Kelvin     float64 `json:"temp_K"`
}

func NewTemperature(celsius float64) Temperature {
	return Temperature{
		Celsius:    round(celsius, 1),
		Fahrenheit: round(celsius*1.8+32, 1),
		Kelvin:     round(celsius+273, 2),
	}
}

func round(value float64, places int) float64 {
	pow := math.Pow(10, float64(places))
	return math.Round(value*pow) / pow
}
