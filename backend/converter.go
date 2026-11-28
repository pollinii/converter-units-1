package backend

import (
	"fmt"
	"math"
	"strings"
)

var units = map[string]map[string]float64{
	"length": {"м":1, "км":1000, "мили":1609.344, "футы":0.3048, "дюймы":0.0254},
	"weight": {"кг":1, "г":0.001, "фунты":0.45359237},
	"volume": {"л":1, "мл":0.001, "м³":1000},
	"time": {"сек":1, "мин":60, "ч":3600, "дни":86400},
	"area": {"м²":1, "км²":1000000, "га":10000, "акры":4046.8564224},
}

func Convert(category string, value float64, from, to string) (float64, error) {
	category = strings.ToLower(category)
	if category == "temperature" {
		c, err := toCelsius(value, from); if err != nil { return 0, err }
		switch to {
		case "°C": return c, nil
		case "°F": return c*9/5+32, nil
		case "K": return c+273.15, nil
		default: return 0, fmt.Errorf("Неизвестная единица: %s", to)
		}
	}
	table, ok := units[category]
	if !ok { return 0, fmt.Errorf("Неизвестная категория") }
	f, ok1 := table[from]; t, ok2 := table[to]
	if !ok1 || !ok2 { return 0, fmt.Errorf("Проверь единицы измерения") }
	return value*f/t, nil
}

func toCelsius(v float64, unit string) (float64, error) {
	switch unit {
	case "°C": return v, nil
	case "°F": return (v-32)*5/9, nil
	case "K": return v-273.15, nil
	default: return 0, fmt.Errorf("Неизвестная единица температуры")
	}
}

func Nutrition(protein, fat, carbs float64) float64 {
	return math.Max(0, protein*4+fat*9+carbs*4)
}
