package suscripciones_test

import (
	"testing"
	"time"

	"github.com/apex-gym-erp/backend/internal/modules/suscripciones"
)

func TestCalculateDiaCorte(t *testing.T) {
	tests := []struct {
		name         string
		date         time.Time
		wantDiaCorte int32
	}{
		{
			name:         "Normal day 15",
			date:         time.Date(2026, 3, 15, 0, 0, 0, 0, time.UTC),
			wantDiaCorte: 15,
		},
		{
			name:         "February 28",
			date:         time.Date(2026, 2, 28, 0, 0, 0, 0, time.UTC),
			wantDiaCorte: 28,
		},
		{
			name:         "February 29 leap year",
			date:         time.Date(2024, 2, 29, 0, 0, 0, 0, time.UTC),
			wantDiaCorte: 28,
		},
		{
			name:         "Day 31 clamped to 28",
			date:         time.Date(2026, 1, 31, 0, 0, 0, 0, time.UTC),
			wantDiaCorte: 28,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := suscripciones.CalculateDiaCorte(tt.date)
			if got != tt.wantDiaCorte {
				t.Errorf("CalculateDiaCorte() = %v, want %v", got, tt.wantDiaCorte)
			}
		})
	}
}
