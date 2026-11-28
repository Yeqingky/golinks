package geoip

import "testing"

func TestCountryFromIPinfoRecord(t *testing.T) {
	got := countryFromRecord(ipinfoRecord{
		CountryCode: " us ",
		Country:     "United States",
	})
	if got.Code != "US" || got.Name != "United States" {
		t.Fatalf("countryFromRecord() = %+v, want US/United States", got)
	}
}

func TestCountryFromIPinfoRecordMissingCode(t *testing.T) {
	if got := countryFromRecord(ipinfoRecord{Country: "Unknown"}); got.Code != "" {
		t.Fatalf("countryFromRecord() code = %q, want empty", got.Code)
	}
}
