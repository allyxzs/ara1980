package main

import "testing"

func TestDemoMerlot(t *testing.T) {
	r, err := planHarvest(demoInput())
	if err != nil {
		t.Fatal(err)
	}
	if r.Status != "in_window" || r.TargetBrix != "22.5-24.5" || r.WindowDaysLeft != 6 {
		t.Errorf("status/target/window: %+v", r)
	}
	if r.SugarGPerL != 245 || r.PotentialAlcoholPct != 12.9 || r.BrixAcidRatio != 3.77 {
		t.Errorf("sugar/alcohol/ratio: %+v", r)
	}
	if r.YieldKg != 1176 || r.Crates20Kg != 59 || r.JuiceL != 800 {
		t.Errorf("yield/crates/juice: %+v", r)
	}
	if len(r.Warnings) != 0 {
		t.Errorf("warnings: %v", r.Warnings)
	}
}

func TestUnderAndOverripe(t *testing.T) {
	in := demoInput()
	in.Brix = 20.8
	r, _ := planHarvest(in)
	if r.Status != "underripe" || r.DaysToWindow != 10 {
		t.Errorf("underripe: %+v", r)
	}
	in.Brix = 26
	in.PH = 3.95
	in.TAGPerL = 4.2
	in.KgPerVine = 7
	r, _ = planHarvest(in)
	if r.Status != "overripe" || len(r.Warnings) != 4 {
		t.Errorf("overripe warnings: %+v", r)
	}
}

func TestValidation(t *testing.T) {
	in := demoInput()
	in.Variety = "tempranillo"
	if _, err := planHarvest(in); err == nil {
		t.Error("unknown variety accepted")
	}
	in = demoInput()
	in.Brix = 40
	if _, err := planHarvest(in); err == nil {
		t.Error("brix range not enforced")
	}
	in = demoInput()
	in.Vines = 0
	if _, err := planHarvest(in); err == nil {
		t.Error("vines range not enforced")
	}
}

func TestGraficoDeterministic(t *testing.T) {
	if graficoSVG() != graficoSVG() {
		t.Error("grafico not deterministic")
	}
}
