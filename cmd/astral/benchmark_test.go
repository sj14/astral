package main

import (
	"testing"
	"time"

	"github.com/sj14/astral/pkg/astral"
)

func BenchmarkCalculateReport(b *testing.B) {
	o := astral.Observer{Latitude: 51.509865, Longitude: -0.118092}
	date := time.Date(2026, 3, 20, 12, 0, 0, 0, time.UTC)
	for b.Loop() {
		calculateReport(o, date)
	}
}
