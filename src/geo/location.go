package geo

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

var zoneTables = []string{
	"/usr/share/zoneinfo/zone.tab",
	"/usr/share/zoneinfo/zone1970.tab",
}

// FromTimezone returns a representative location for the system timezone.
// It first resolves the timezone name and looks up its coordinates in the
// system zone tables. If that fails, it derives longitude from the current
// UTC offset and uses latitude 0. A non-nil error reports an unreadable zone
// table while still returning the fallback location.
func FromTimezone() (lat, lon float64, source string, err error) {
	if name := systemTimezone(); name != "" {
		var lookupErrs []error
		for _, table := range zoneTables {
			lat, lon, ok, lookupErr := lookupZoneIn(table, name)
			if lookupErr != nil {
				lookupErrs = append(lookupErrs, fmt.Errorf("%s: %w", table, lookupErr))
				continue
			}
			if ok {
				return lat, lon, name, nil
			}
		}
		err = errors.Join(lookupErrs...)
	}
	_, offset := time.Now().Zone()
	return 0, normalizeLon(float64(offset) / 3600 * 15), "UTC offset", err
}

func systemTimezone() string {
	if tz := os.Getenv("TZ"); tz != "" {
		tz = strings.TrimPrefix(tz, ":")
		if idx := strings.LastIndex(tz, "zoneinfo/"); idx >= 0 {
			return tz[idx+len("zoneinfo/"):]
		}
		if !strings.HasPrefix(tz, "/") {
			return tz
		}
	}
	if by, err := os.ReadFile("/etc/timezone"); err == nil {
		if name := strings.TrimSpace(string(by)); name != "" {
			return name
		}
	}
	if target, err := filepath.EvalSymlinks("/etc/localtime"); err == nil {
		if idx := strings.Index(target, "zoneinfo/"); idx >= 0 {
			return target[idx+len("zoneinfo/"):]
		}
	}
	return ""
}

func lookupZoneIn(path, name string) (lat, lon float64, ok bool, err error) {
	f, openErr := os.Open(path)
	if openErr != nil {
		if os.IsNotExist(openErr) {
			return 0, 0, false, nil
		}
		return 0, 0, false, openErr
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 3 || fields[2] != name {
			continue
		}
		lat, lon, ok = parseISO6709(fields[1])
		return lat, lon, ok, nil
	}
	if err := scanner.Err(); err != nil {
		return 0, 0, false, err
	}
	return 0, 0, false, nil
}

// parseISO6709 parses a zone.tab coordinate such as +5230+01322 or
// +404251-0740023.
func parseISO6709(s string) (lat, lon float64, ok bool) {
	sep := -1
	for i := 1; i < len(s); i++ {
		if s[i] == '+' || s[i] == '-' {
			sep = i
			break
		}
	}
	if sep < 0 {
		return 0, 0, false
	}

	lat, ok = parseCoord(s[:sep], 2)
	if !ok || lat < -90 || lat > 90 {
		return 0, 0, false
	}
	lon, ok = parseCoord(s[sep:], 3)
	if !ok || lon < -180 || lon > 180 {
		return 0, 0, false
	}
	return lat, lon, true
}

func parseCoord(part string, degDigits int) (float64, bool) {
	if len(part) != degDigits+3 && len(part) != degDigits+5 {
		return 0, false
	}

	sign := 1.0
	switch part[0] {
	case '+':
	case '-':
		sign = -1
	default:
		return 0, false
	}

	degEnd := 1 + degDigits
	deg, err := strconv.Atoi(part[1:degEnd])
	if err != nil {
		return 0, false
	}
	minEnd := degEnd + 2
	min, err := strconv.Atoi(part[degEnd:minEnd])
	if err != nil || min > 59 {
		return 0, false
	}

	var sec int
	if len(part) == degDigits+5 {
		sec, err = strconv.Atoi(part[minEnd : minEnd+2])
		if err != nil || sec > 59 {
			return 0, false
		}
	}

	return sign * (float64(deg) + float64(min)/60 + float64(sec)/3600), true
}

func normalizeLon(lon float64) float64 {
	for lon > 180 {
		lon -= 360
	}
	for lon < -180 {
		lon += 360
	}
	return lon
}
