package main

import (
	"fmt"
	"math"
)

// Grape varieties, ripeness windows and the harvest notebook.
// Field notebook only: not professional enological guidance.

type HarvestInput struct {
	Variety   string  `json:"variety"`
	Brix      float64 `json:"brix"`
	PH        float64 `json:"ph"`
	TAGPerL   float64 `json:"ta_g_l"`
	Vines     int     `json:"vines"`
	KgPerVine float64 `json:"kg_per_vine"`
}

type HarvestResult struct {
	Variety             string   `json:"variety"`
	Status              string   `json:"status"`
	TargetBrix          string   `json:"target_brix"`
	DaysToWindow        int      `json:"days_to_window"`
	WindowDaysLeft      int      `json:"window_days_left"`
	SugarGPerL          float64  `json:"sugar_g_l"`
	PotentialAlcoholPct float64  `json:"potential_alcohol_pct"`
	BrixAcidRatio       float64  `json:"brix_acid_ratio"`
	YieldKg             float64  `json:"yield_kg"`
	Crates20Kg          int      `json:"crates_20kg"`
	JuiceL              float64  `json:"juice_l"`
	Warnings            []string `json:"warnings"`
}

// Typical picking windows in degrees Brix (field reference, not a rule).
var brixWindows = map[string][2]float64{
	"cabernet_sauvignon": {23, 25},
	"merlot":             {22.5, 24.5},
	"chardonnay":         {21, 23},
	"pinot_noir":         {22, 24},
	"syrah":              {23, 25.5},
	"sauvignon_blanc":    {20.5, 22.5},
	"riesling":           {19, 21.5},
	"malbec":             {23, 25},
}

func demoInput() HarvestInput {
	return HarvestInput{Variety: "merlot", Brix: 23.4, PH: 3.55, TAGPerL: 6.2, Vines: 420, KgPerVine: 2.8}
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }
func round2(v float64) float64 { return math.Round(v*100) / 100 }

func planHarvest(in HarvestInput) (HarvestResult, error) {
	win, ok := brixWindows[in.Variety]
	if !ok {
		return HarvestResult{}, fmt.Errorf("unknown variety %q", in.Variety)
	}
	if in.Brix < 10 || in.Brix > 35 {
		return HarvestResult{}, fmt.Errorf("brix must be between 10 and 35")
	}
	if in.PH < 2.5 || in.PH > 4.5 {
		return HarvestResult{}, fmt.Errorf("ph must be between 2.5 and 4.5")
	}
	if in.TAGPerL < 2 || in.TAGPerL > 15 {
		return HarvestResult{}, fmt.Errorf("ta_g_l must be between 2 and 15")
	}
	if in.Vines < 1 || in.Vines > 100000 {
		return HarvestResult{}, fmt.Errorf("vines must be between 1 and 100000")
	}
	if in.KgPerVine < 0.1 || in.KgPerVine > 20 {
		return HarvestResult{}, fmt.Errorf("kg_per_vine must be between 0.1 and 20")
	}
	res := HarvestResult{Variety: in.Variety, Warnings: []string{}}
	res.TargetBrix = fmt.Sprintf("%s-%s", fmtNum(win[0]), fmtNum(win[1]))
	// Brix typically climbs ~0.18/day in the final ripening stretch.
	switch {
	case in.Brix < win[0]:
		res.Status = "underripe"
		res.DaysToWindow = int(math.Ceil((win[0] - in.Brix) / 0.18))
		res.Warnings = append(res.Warnings, "underripe_pick")
	case in.Brix > win[1]:
		res.Status = "overripe"
		res.Warnings = append(res.Warnings, "overripe_pick")
	default:
		res.Status = "in_window"
		res.WindowDaysLeft = int(math.Floor((win[1] - in.Brix) / 0.18))
	}
	res.SugarGPerL = math.Round(in.Brix * 10.45)
	res.PotentialAlcoholPct = round1(in.Brix * 0.55)
	res.BrixAcidRatio = round2(in.Brix / in.TAGPerL)
	res.YieldKg = round1(float64(in.Vines) * in.KgPerVine)
	res.Crates20Kg = int(math.Ceil(res.YieldKg / 20))
	res.JuiceL = math.Round(res.YieldKg * 0.68)
	if in.PH > 3.8 {
		res.Warnings = append(res.Warnings, "high_ph")
	}
	if in.TAGPerL < 5 {
		res.Warnings = append(res.Warnings, "low_acid")
	}
	if in.TAGPerL > 9 {
		res.Warnings = append(res.Warnings, "sharp_acid")
	}
	if in.KgPerVine > 6 {
		res.Warnings = append(res.Warnings, "heavy_crop")
	}
	return res, nil
}
