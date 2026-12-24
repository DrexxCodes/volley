package plan

import (
	"testing"

	"volley/backend/models"
)

func TestUnderAndEnabled(t *testing.T) {
	if !Under(5, Unlimited) || !Under(99, 100) || Under(100, 100) || Under(0, 0) {
		t.Fatal("Under gave a wrong answer")
	}
	if !Enabled(Unlimited) || !Enabled(1) || Enabled(0) {
		t.Fatal("Enabled gave a wrong answer")
	}
}

func TestMB(t *testing.T) {
	if MB(Unlimited) != Unlimited || MB(2) != 2<<20 {
		t.Fatal("MB conversion is wrong")
	}
}

func TestRegionAllowed(t *testing.T) {
	l := models.PlanLimits{Regions: []string{"fra"}}
	if !RegionAllowed(l, "fra") || RegionAllowed(l, "iad") {
		t.Fatal("explicit list not honored")
	}
	if !RegionAllowed(models.PlanLimits{Regions: []string{"*"}}, "anything") {
		t.Fatal("wildcard not honored")
	}
}

func TestValidate(t *testing.T) {
	for slug, l := range Defaults() {
		if err := Validate(l); err != nil {
			t.Fatalf("default plan %s is invalid: %v", slug, err)
		}
	}
	bad := Defaults()["free"]
	bad.MaxTunnels = -2
	if Validate(bad) == nil {
		t.Fatal("-2 should be rejected")
	}
}

func TestDefaultsClimb(t *testing.T) {
	d := Defaults()
	if !(d["free"].RequestsPerDay < d["pro"].RequestsPerDay && d["pro"].RequestsPerDay < d["scale"].RequestsPerDay) {
		t.Fatal("tiers should grow")
	}
}
