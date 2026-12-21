package utils

import (
	"fmt"
	"math"

	"github.com/flopp/go-coordsparser"
)

type LatLon struct {
	Lat float64
	Lon float64
}

// Validate checks if the coordinates are within valid ranges:
// latitude: -90 to 90, longitude: -180 to 180
func (ll LatLon) Validate() error {
	if ll.Lat < -90 || ll.Lat > 90 {
		return fmt.Errorf("latitude %f out of range [-90, 90]", ll.Lat)
	}
	if ll.Lon < -180 || ll.Lon > 180 {
		return fmt.Errorf("longitude %f out of range [-180, 180]", ll.Lon)
	}
	return nil
}

func ParseLatLon(input string) (LatLon, error) {
	lat, lon, err := coordsparser.Parse(input)
	if err != nil {
		return LatLon{}, err
	}
	result := LatLon{Lat: lat, Lon: lon}
	if err := result.Validate(); err != nil {
		return LatLon{}, err
	}
	return result, nil
}

func deg2rad(d float64) float64 {
	return d * math.Pi / 180.0
}

func Distance(aa LatLon, bb LatLon) float64 {

	const earthRadiusKM float64 = 6371.0

	lat1 := deg2rad(aa.Lat)
	lon1 := deg2rad(aa.Lon)
	lat2 := deg2rad(bb.Lat)
	lon2 := deg2rad(bb.Lon)

	dlat := lat2 - lat1
	dlon := lon2 - lon1

	a := math.Pow(math.Sin(dlat/2), 2) + math.Cos(lat1)*math.Cos(lat2)*math.Pow(math.Sin(dlon/2), 2)
	distance := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a)) * earthRadiusKM

	return distance
}
