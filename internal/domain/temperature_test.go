package domain

import "testing"

func TestNewTemperature(t *testing.T) {
	tests := []struct {
		name string
		c    float64
		want Temperature
	}{
		{
			name: "example from challenge",
			c:    28.5,
			want: Temperature{
				Celsius:    28.5,
				Fahrenheit: 83.3,
				Kelvin:     301.5,
			},
		},
		{
			name: "zero celsius",
			c:    0,
			want: Temperature{
				Celsius:    0,
				Fahrenheit: 32,
				Kelvin:     273,
			},
		},
		{
			name: "negative celsius",
			c:    -10,
			want: Temperature{
				Celsius:    -10,
				Fahrenheit: 14,
				Kelvin:     263,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NewTemperature(tt.c)

			if got.Celsius != tt.want.Celsius {
				t.Errorf("Celsius = %v, want %v", got.Celsius, tt.want.Celsius)
			}
			if got.Fahrenheit != tt.want.Fahrenheit {
				t.Errorf("Fahrenheit = %v, want %v", got.Fahrenheit, tt.want.Fahrenheit)
			}
			if got.Kelvin != tt.want.Kelvin {
				t.Errorf("Kelvin = %v, want %v", got.Kelvin, tt.want.Kelvin)
			}
		})
	}
}
