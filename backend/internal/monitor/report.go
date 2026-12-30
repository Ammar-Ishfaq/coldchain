package monitor

import (
	"math"
	"time"

	"github.com/Ammar-Ishfaq/coldchain/backend/internal/db"
)

// Report summarises a period the way a quality auditor reads it.
type Report struct {
	Samples        int     `json:"samples"`
	Min            float64 `json:"min"`
	Max            float64 `json:"max"`
	Avg            float64 `json:"avg"`
	MKT            float64 `json:"mkt"` // mean kinetic temperature
	InRangePct     float64 `json:"in_range_pct"`
	Excursions     int     `json:"excursions"`
	MinutesOutside float64 `json:"minutes_outside"`
}

// ΔH/R in kelvin for the conventional ΔH = 83.144 kJ/mol.
const activation = 83144.0 / 8.314472

// Summarise expects readings oldest first. Gaps longer than maxGap are not
// counted as time outside the limits, since nothing is known about them.
func Summarise(rs []db.Reading, min, max float64, maxGap time.Duration) Report {
	var rep Report
	if len(rs) == 0 {
		return rep
	}
	rep.Samples, rep.Min, rep.Max = len(rs), rs[0].Temp, rs[0].Temp
	var sum, arrhenius float64
	inRange, outside := 0, false
	for i, r := range rs {
		rep.Min, rep.Max = math.Min(rep.Min, r.Temp), math.Max(rep.Max, r.Temp)
		sum += r.Temp
		arrhenius += math.Exp(-activation / (r.Temp + 273.15))
		out := r.Temp < min || r.Temp > max
		if !out {
			inRange++
		} else if !outside {
			rep.Excursions++
		}
		outside = out
		if out && i+1 < len(rs) {
			if gap := rs[i+1].Timestamp.Sub(r.Timestamp); gap <= maxGap {
				rep.MinutesOutside += gap.Minutes()
			}
		}
	}
	n := float64(len(rs))
	rep.Avg = sum / n
	rep.MKT = activation/-math.Log(arrhenius/n) - 273.15
	rep.InRangePct = 100 * float64(inRange) / n
	return rep
}

// Downsample thins readings (oldest first) to at most n points for charting.
// Each time slice keeps its coldest and warmest reading, so a short spike is
// never averaged away.
func Downsample(rs []db.Reading, n int) []db.Reading {
	if len(rs) <= n || n < 2 {
		return rs
	}
	start := rs[0].Timestamp
	width := rs[len(rs)-1].Timestamp.Sub(start)/time.Duration(n/2) + 1
	out := make([]db.Reading, 0, n)
	for i := 0; i < len(rs); {
		slice := rs[i].Timestamp.Sub(start) / width
		lo, hi := i, i
		for ; i < len(rs) && rs[i].Timestamp.Sub(start)/width == slice; i++ {
			if rs[i].Temp < rs[lo].Temp {
				lo = i
			}
			if rs[i].Temp > rs[hi].Temp {
				hi = i
			}
		}
		out = append(out, rs[min(lo, hi)])
		if lo != hi {
			out = append(out, rs[max(lo, hi)])
		}
	}
	return out
}
