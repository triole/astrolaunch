package calc

import (
	"math"
	"time"
)

// lunarMeanLongitude returns the Moon's mean longitude in degrees.
func lunarMeanLongitude(at time.Time) float64 {
	t := (julianDay(at) - 2451545.0) / 36525.0
	return 218.3164477 + 481267.88123421*t - 0.0015786*t*t +
		t*t*t/538841 - t*t*t*t/65194000
}

// lunarPosition returns the Moon's apparent geocentric ecliptic longitude and
// latitude in degrees, and its distance in kilometres. It follows Meeus,
// Astronomical Algorithms, chapter 47 (truncated ELP2000 series).
func lunarPosition(at time.Time) (longitude, latitude, distance float64) {
	t := (julianDay(at) - 2451545.0) / 36525.0

	meanLongitude := lunarMeanLongitude(at)
	meanElongation := 297.8501921 + 445267.1114034*t - 0.0018819*t*t +
		t*t*t/545868 - t*t*t*t/113065000
	sunAnomaly := 357.5291092 + 35999.0502909*t - 0.0001536*t*t + t*t*t/24490000
	moonAnomaly := 134.9633964 + 477198.8675055*t + 0.0087414*t*t +
		t*t*t/69699 - t*t*t*t/14712000
	argument := 93.2720950 + 483202.0175233*t - 0.0036539*t*t -
		t*t*t/3526000 + t*t*t*t/863310000

	a1 := 119.75 + 131.849*t
	a2 := 53.09 + 479264.290*t
	a3 := 313.45 + 481266.484*t
	eccentricity := 1 - 0.002516*t - 0.0000074*t*t

	var sumLongitude, sumDistance, sumLatitude float64
	for _, term := range lunarLongitudeDistance {
		arg := (meanElongation*float64(term.d) +
			sunAnomaly*float64(term.m) +
			moonAnomaly*float64(term.mp) +
			argument*float64(term.f)) * radPerDegree
		factor := eccentricityFactor(eccentricity, term.m)
		sumLongitude += term.longitude * factor * math.Sin(arg)
		sumDistance += term.distance * factor * math.Cos(arg)
	}
	for _, term := range lunarLatitudeTerms {
		arg := (meanElongation*float64(term.d) +
			sunAnomaly*float64(term.m) +
			moonAnomaly*float64(term.mp) +
			argument*float64(term.f)) * radPerDegree
		sumLatitude += term.latitude * eccentricityFactor(eccentricity, term.m) * math.Sin(arg)
	}

	sumLongitude += 3958*math.Sin(a1*radPerDegree) +
		1962*math.Sin((meanLongitude-argument)*radPerDegree) +
		318*math.Sin(a2*radPerDegree)
	sumLatitude += -2235*math.Sin(meanLongitude*radPerDegree) +
		382*math.Sin(a3*radPerDegree) +
		175*math.Sin((a1-argument)*radPerDegree) +
		175*math.Sin((a1+argument)*radPerDegree) +
		127*math.Sin((meanLongitude-moonAnomaly)*radPerDegree) -
		115*math.Sin((meanLongitude+moonAnomaly)*radPerDegree)

	longitude = math.Mod(meanLongitude+sumLongitude/1e6+nutationLongitude(at)/3600, 360)
	if longitude < 0 {
		longitude += 360
	}
	latitude = sumLatitude / 1e6
	distance = 385000.56 + sumDistance/1000
	return longitude, latitude, distance
}

// eccentricityFactor applies the E correction for terms containing the Sun's
// mean anomaly.
func eccentricityFactor(e float64, m int) float64 {
	switch m {
	case 0:
		return 1
	case 1, -1:
		return e
	case 2, -2:
		return e * e
	default:
		return 1
	}
}

// moonElongation returns the Moon's apparent elongation from the Sun in radians.
func moonElongation(at time.Time) float64 {
	longitude, _, _ := lunarPosition(at)
	sun := solarLongitude(at) / radPerDegree
	return (longitude - sun) * radPerDegree
}

// meanObliquity returns the mean obliquity of the ecliptic in radians.
func meanObliquity(t float64) float64 {
	seconds := 21.448 - 46.8150*t - 0.00059*t*t + 0.001813*t*t*t
	return (23 + 26.0/60 + seconds/3600) * radPerDegree
}

// moonLibration returns the geocentric optical libration in longitude and
// latitude in radians. Longitude follows the Moon's true-minus-mean longitude;
// latitude uses the IAU lunar pole projected onto the ecliptic.
func moonLibration(at time.Time) (longitude, latitude float64) {
	moonLongitude, moonLatitude, _ := lunarPosition(at)
	t := (julianDay(at) - 2451545.0) / 36525.0
	obliquity := meanObliquity(t)

	poleRightAscension := (269.9949 + 0.0031*t - 0.0028*t*t) * radPerDegree
	poleDeclination := (66.5392 + 0.0130*t + 0.0028*t*t) * radPerDegree

	poleLongitude := math.Atan2(
		math.Sin(poleRightAscension)*math.Cos(obliquity)+
			math.Tan(poleDeclination)*math.Sin(obliquity),
		math.Cos(poleRightAscension),
	)
	poleLatitude := math.Asin(
		math.Sin(poleDeclination)*math.Cos(obliquity) -
			math.Cos(poleDeclination)*math.Sin(obliquity)*math.Sin(poleRightAscension),
	)

	// Direction from the Moon to Earth: opposite the geocentric Moon direction.
	earthLongitude := (moonLongitude + 180) * radPerDegree
	earthLatitude := -moonLatitude * radPerDegree
	latitude = math.Asin(
		math.Sin(earthLatitude)*math.Sin(poleLatitude) +
			math.Cos(earthLatitude)*math.Cos(poleLatitude)*
				math.Cos(earthLongitude-poleLongitude),
	)

	longitude = math.Remainder(
		(moonLongitude-lunarMeanLongitude(at))*radPerDegree, 2*math.Pi,
	)
	return longitude, latitude
}
