package session

import "testing"

func TestHaversineDistanceKm(t *testing.T) {
	// Distance between Paris (48.8566, 2.3522) and New York (40.7128, -74.0060)
	d := haversineDistanceKm(48.8566, 2.3522, 40.7128, -74.0060)
	if d < 5800 || d > 5900 { // ~5840km
		t.Fatalf("expected distance around 5840km, got %f", d)
	}
}

func TestEvaluateImpossibleTravel_Disabled(t *testing.T) {
	cfg := ImpossibleTravelConfig{Enabled: false}
	res := evaluateImpossibleTravel(cfg, 0, 0, 10, 10, 3600)
	if res.Flagged {
		t.Fatalf("expected no flag when disabled, got %#v", res)
	}
}

func TestEvaluateImpossibleTravel_TooClose(t *testing.T) {
	cfg := ImpossibleTravelConfig{
		Enabled:       true,
		MinDistanceKm: 100,
	}
	res := evaluateImpossibleTravel(cfg, 0, 0, 0.1, 0.1, 3600)
	if res.Flagged {
		t.Fatalf("expected no flag for short distance, got %#v", res)
	}
}

func TestEvaluateImpossibleTravel_TooSoon(t *testing.T) {
	cfg := ImpossibleTravelConfig{
		Enabled:            true,
		MinDistanceKm:      1,
		MinTimeDiffSeconds: 3600,
	}
	// 10 minutes, but require >= 60 minutes
	res := evaluateImpossibleTravel(cfg, 0, 0, 10, 10, 600)
	if res.Flagged {
		t.Fatalf("expected no flag for short time diff, got %#v", res)
	}
}

func TestEvaluateImpossibleTravel_Impossible(t *testing.T) {
	cfg := ImpossibleTravelConfig{
		Enabled:       true,
		MaxSpeedKmh:   900,  // typical long-haul aircraft cruise
		MinDistanceKm: 1000, // ensure evaluation happens
	}
	// 2000km in 1h => 2000km/h, clearly above 900km/h threshold
	res := evaluateImpossibleTravel(cfg, 0, 0, 0, 18, 3600)
	if !res.Flagged {
		t.Fatalf("expected impossible travel to be flagged, got %#v", res)
	}
	if res.SpeedKmh <= cfg.MaxSpeedKmh {
		t.Fatalf("expected speed above threshold, got %f", res.SpeedKmh)
	}
}
