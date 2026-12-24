package godates

import (
	"testing"
	"time"
)

func TestGetLocation(t *testing.T) {
	tests := []struct {
		input    string
		wantName string
	}{
		{"Europe/Moscow", "Europe/Moscow"},
		{"UTC", "UTC"},
		{"", "UTC"},             // пустое имя → UTC
		{"Invalid/Zone", "UTC"}, // неизвестная → UTC, не nil
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			loc := GetLocation(tt.input)
			if loc == nil {
				t.Fatal("GetLocation вернул nil")
			}
			if got := loc.String(); got != tt.wantName {
				t.Errorf("GetLocation(%q) = %q, want %q", tt.input, got, tt.wantName)
			}
		})
	}
}

func TestGetLocation_AbbrevFromTZData(t *testing.T) {
	// С встроенной tzdata MST-токен должен быть "MSK",
	// а не "Europe/Moscow" (как было бы с FixedZone).
	d := time.Date(2024, 3, 5, 12, 0, 0, 0, time.UTC)
	got := d.In(GetLocation("Europe/Moscow")).Format("MST")
	if got != "MSK" {
		t.Errorf("MST = %q, want %q", got, "MSK")
	}
}
