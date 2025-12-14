package session

import "math"

// ImpossibleTravelConfig defines thresholds for impossible travel detection.
//
// NOTE: At this stage, only a non-blocking "flag" action is implemented. Future
// iterations may add "challenge" or "block" actions which would enforce
// additional verification or reject the session activation.
//
// All distances are expressed in kilometers (km), speeds in kilometers per hour (km/h).
type ImpossibleTravelConfig struct {
	// Enabled toggles impossible travel checks.
	Enabled bool

	// MaxSpeedKmh is the maximum effective travel speed between two subsequent
	// authentications that is considered legitimate.
	MaxSpeedKmh float64

	// MinDistanceKm is the minimum distance required between two locations before
	// impossible travel is evaluated. This avoids noise for small moves within
	// the same city or region.
	MinDistanceKm float64

	// MinTimeDiffSeconds is the minimum time difference between two
	// authentications before the check is evaluated.
	MinTimeDiffSeconds float64
}

// ImpossibleTravelResult captures the outcome of an impossible travel check.
type ImpossibleTravelResult struct {
	// Flagged indicates whether this session activation was flagged as
	// impossible travel according to the configured thresholds.
	Flagged bool

	// DistanceKm is the computed great-circle distance in kilometers between the
	// previous and current locations. Zero if unavailable.
	DistanceKm float64

	// SpeedKmh is the effective travel speed between the two authentications in
	// kilometers per hour. Zero if unavailable.
	SpeedKmh float64
}

// haversineDistanceKm computes the great-circle distance between two points on
// Earth using the Haversine formula. The inputs are latitude and longitude in
// decimal degrees.
func haversineDistanceKm(lat1, lon1, lat2, lon2 float64) float64 {
	const earthRadiusKm = 6371.0

	toRad := func(d float64) float64 { return d * math.Pi / 180 }

	dLat := toRad(lat2 - lat1)
	dLon := toRad(lon2 - lon1)

	lat1Rad := toRad(lat1)
	lat2Rad := toRad(lat2)

	a := math.Sin(dLat/2)*math.Sin(dLat/2) + math.Sin(dLon/2)*math.Sin(dLon/2)*math.Cos(lat1Rad)*math.Cos(lat2Rad)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return earthRadiusKm * c
}

// evaluateImpossibleTravel compares two locations and timestamps and returns a
// non-blocking flag if the movement appears impossible according to the
// provided configuration. Callers are responsible for persisting or acting on
// the result.
func evaluateImpossibleTravel(cfg ImpossibleTravelConfig, prevLat, prevLon, currLat, currLon float64, timeDiffSeconds float64) ImpossibleTravelResult {
	if !cfg.Enabled {
		return ImpossibleTravelResult{}
	}

	if timeDiffSeconds <= 0 {
		return ImpossibleTravelResult{}
	}

	if cfg.MinTimeDiffSeconds > 0 && timeDiffSeconds < cfg.MinTimeDiffSeconds {
		return ImpossibleTravelResult{}
	}

	distanceKm := haversineDistanceKm(prevLat, prevLon, currLat, currLon)
	if cfg.MinDistanceKm > 0 && distanceKm < cfg.MinDistanceKm {
		return ImpossibleTravelResult{DistanceKm: distanceKm}
	}

	hours := timeDiffSeconds / 3600.0
	if hours <= 0 {
		return ImpossibleTravelResult{DistanceKm: distanceKm}
	}

	speedKmh := distanceKm / hours

	// Only "flag" action is implemented here. Any blocking / challenging logic
	// must be implemented by callers based on the Flagged field.
	flagged := cfg.MaxSpeedKmh > 0 && speedKmh > cfg.MaxSpeedKmh

	return ImpossibleTravelResult{
		Flagged:    flagged,
		DistanceKm: distanceKm,
		SpeedKmh:   speedKmh,
	}
}
