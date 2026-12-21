package app

import "testing"

func TestClubLastMod(t *testing.T) {
	tests := []struct {
		name           string
		updated, added string
		want           string
	}{
		{"updated", "2026-02-03", "2025-01-01", "2026-02-03"},
		{"only added", "", "2025-01-01", "2025-01-01"},
		{"invalid updated falls back", "2026-10--28", "2025-01-01", "2025-01-01"},
		{"year too small", "0206-05-14", "", ""},
		{"future", "2999-01-01", "", ""},
		{"garbage", "yesterday", "", ""},
	}
	for _, tt := range tests {
		c := &Club{UpdatedRaw: tt.updated, AddedRaw: tt.added}
		if got := c.LastMod(); got != tt.want {
			t.Errorf("%s: got %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestProcessCitiesSheetWithCoordinates(t *testing.T) {
	data := &Data{
		Cities:  make([]*City, 0),
		CityMap: make(map[string]*City),
	}

	rows := [][]string{
		{"NAME", "COORDINATES", "USED"},
		{"Berlin", "52.5200, 13.4050", "true"},
		{"Munich", "48.1351, 11.5820", "true"},
		{"Hamburg", "", "false"}, // no coordinates
		{"InvalidCity", "invalid coords", "false"},
		{"OutOfRange", "91.0, 13.4050", "false"}, // latitude out of range
	}

	err := processCitiesSheet("CITIES", rows, data)
	if err != nil {
		t.Fatalf("processCitiesSheet() error = %v", err)
	}

	// Check Berlin has coordinates
	berlin := data.CityMap["Berlin"]
	if berlin == nil {
		t.Fatal("Berlin city not found")
	}
	if berlin.LatLon == nil {
		t.Fatal("Berlin should have coordinates")
	}
	if berlin.LatLon.Lat != 52.5200 || berlin.LatLon.Lon != 13.4050 {
		t.Errorf("Berlin coordinates = %+v, want {Lat:52.5200, Lon:13.4050}", berlin.LatLon)
	}

	// Check Munich has coordinates
	munich := data.CityMap["Munich"]
	if munich == nil {
		t.Fatal("Munich city not found")
	}
	if munich.LatLon == nil {
		t.Fatal("Munich should have coordinates")
	}
	if munich.LatLon.Lat != 48.1351 || munich.LatLon.Lon != 11.5820 {
		t.Errorf("Munich coordinates = %+v, want {Lat:48.1351, Lon:11.5820}", munich.LatLon)
	}

	// Check Hamburg has no coordinates
	hamburg := data.CityMap["Hamburg"]
	if hamburg == nil {
		t.Fatal("Hamburg city not found")
	}
	if hamburg.LatLon != nil {
		t.Errorf("Hamburg should not have coordinates, got %+v", hamburg.LatLon)
	}

	// Check InvalidCity has no coordinates (invalid format)
	invalid := data.CityMap["InvalidCity"]
	if invalid == nil {
		t.Fatal("InvalidCity should exist")
	}
	if invalid.LatLon != nil {
		t.Errorf("InvalidCity should not have coordinates, got %+v", invalid.LatLon)
	}

	// Check OutOfRange has no coordinates (out of range)
	outOfRange := data.CityMap["OutOfRange"]
	if outOfRange == nil {
		t.Fatal("OutOfRange should exist")
	}
	if outOfRange.LatLon != nil {
		t.Errorf("OutOfRange should not have coordinates, got %+v", outOfRange.LatLon)
	}
}

func TestProcessCitiesSheetCoordinatesPrecedence(t *testing.T) {
	// Simulate a city already created from clubs
	existingCity := &City{
		Name: "Berlin",
		Clubs: []*Club{},
	}

	data := &Data{
		Cities:  []*City{existingCity},
		CityMap: map[string]*City{"Berlin": existingCity},
	}

	rows := [][]string{
		{"NAME", "COORDINATES", "USED"},
		{"Berlin", "52.5200, 13.4050", "true"},
	}

	err := processCitiesSheet("CITIES", rows, data)
	if err != nil {
		t.Fatalf("processCitiesSheet() error = %v", err)
	}

	// Check Berlin now has coordinates from the sheet
	if existingCity.LatLon == nil {
		t.Fatal("Berlin should have coordinates from sheet")
	}
	if existingCity.LatLon.Lat != 52.5200 || existingCity.LatLon.Lon != 13.4050 {
		t.Errorf("Berlin coordinates = %+v, want {Lat:52.5200, Lon:13.4050}", existingCity.LatLon)
	}
}
