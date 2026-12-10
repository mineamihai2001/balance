package app

import (
	"testing"
	"time"

	"github.com/mineamihai2001/balance/lib/balance/model"
)

func TestEnrichGoalAndLoan(t *testing.T) {
	targetMonth := time.Now().UTC().AddDate(0, 5, 0).Format("2006-01")
	g := model.Goal{
		Name:          "Vacanță",
		CurrentAmount: 2000,
		TargetAmount:  7000,
		TargetDate:    targetMonth,
	}
	EnrichGoal(&g)
	if g.ProgressPercent < 28 || g.ProgressPercent > 29 {
		t.Fatalf("expected ~28.57%%, got %.2f", g.ProgressPercent)
	}
	if g.MonthlyRequired < 800 || g.MonthlyRequired > 1250 {
		t.Fatalf("expected monthly required around 1000, got %.2f", g.MonthlyRequired)
	}

	l := model.Loan{
		OriginalAmount:   10000,
		RemainingBalance: 2500,
	}
	EnrichLoan(&l)
	if l.ProgressPercent != 75 {
		t.Fatalf("expected 75%% loan progress, got %.2f", l.ProgressPercent)
	}
}
