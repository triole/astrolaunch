package calc

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/sixdouglas/suncalc"
)

func Init(now time.Time, lat, lon float64) (calc Calc) {
	calc = newDataset()
	calc.Time.Time = now
	calc.Location.Lat = lat
	calc.Location.Lon = lon
	arr := suncalc.GetTimes(now, lat, lon)
	for key, val := range arr {
		calc.Sun[sunKey(toSnakeCase(string(key)))] = toLocalTime(val.Value)
	}
	res2 := suncalc.GetMoonTimes(now, calc.Location.Lat, calc.Location.Lon, false)
	calc.Moon["rise"] = res2.Rise
	calc.Moon["set"] = res2.Set
	calc.Day.Length = calc.Sun["set"].Sub(calc.Sun["rise"])

	hours := math.Floor(calc.Day.Length.Hours())
	minutes := math.Floor(calc.Day.Length.Minutes() - (hours * 60.0))
	calc.Day.LengthHR = fmt.Sprintf("%2dh %2dm", int(hours), int(minutes))
	return
}

func sunKey(key string) string {
	switch key {
	case "sunrise":
		return "rise"
	case "sunrise_end":
		return "rise_end"
	case "sunset":
		return "set"
	case "sunset_start":
		return "set_start"
	}
	return key
}

func toSnakeCase(s string) string {
	var result string
	for i, v := range s {
		if i > 0 && v >= 'A' && v <= 'Z' {
			result += "_"
		}
		result += string(v)
	}
	return strings.ToLower(result)
}
