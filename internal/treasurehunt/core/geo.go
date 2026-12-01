package core

import "math"

const earthRadiusMeters = 6_371_000

// Distance is the great-circle distance between two points in meters,
// by the haversine formula.
func Distance(fromLat, fromLong, toLat, toLong float64) float64 {
	radians := math.Pi / 180
	deltaLat := (toLat - fromLat) * radians
	deltaLong := (toLong - fromLong) * radians
	chord := math.Pow(math.Sin(deltaLat/2), 2) +
		math.Cos(fromLat*radians)*math.Cos(toLat*radians)*
			math.Pow(math.Sin(deltaLong/2), 2)
	return earthRadiusMeters * 2 *
		math.Atan2(math.Sqrt(chord), math.Sqrt(1-chord))
}

// Temperature is how close a location check came, for a player.
type Temperature struct {
	Level   string
	Message string
}

// TemperatureAt words a distance in meters the way the Rails app did.
func TemperatureAt(distance float64) Temperature {
	switch {
	case distance <= 50:
		return Temperature{"hot", "🔥 You're very close! Time to claim!"}
	case distance <= 100:
		return Temperature{"warm", "🟠 You're warm! Look around carefully."}
	case distance <= 200:
		return Temperature{"closer", "🟡 Getting closer! Keep going."}
	default:
		return Temperature{"cold", "🔵 Keep searching — you're far away."}
	}
}

// WithinRadius reports whether a point is inside a location's unlock
// radius, 200 meters when it has none, as Rails' within_radius? did.
func (location Location) WithinRadius(lat, long float64) bool {
	radius := float64(200)
	if location.UnlockRadius != nil {
		radius = float64(*location.UnlockRadius)
	}
	return Distance(lat, long, location.Lat, location.Long) <= radius
}
