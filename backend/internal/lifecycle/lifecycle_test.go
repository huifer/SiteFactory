package lifecycle

import (
	"testing"
	"time"
)

func TestAllowedTransitions(t *testing.T) {
	if err := ValidateTransition(Idea, Research); err != nil {
		t.Fatal(err)
	}
	if err := ValidateTransition(Launched, Scale); err == nil {
		t.Fatal("launched should go through growth before scale")
	}
	if err := ValidateTransition(Growth, Scale); err != nil {
		t.Fatal(err)
	}
}

func TestRecommendDoesNotKillMissingData(t *testing.T) {
	launch := timeNow()
	decision := Recommend(ReviewNode{DaysAfterLaunch: 180}, launch, Metrics{}, 50, 500)
	if decision.Recommendation == "kill" {
		t.Fatal("missing data must not trigger kill")
	}
}

func TestRecommendScale(t *testing.T) {
	decision := Recommend(ReviewNode{DaysAfterLaunch: 180}, timeNow(), Metrics{Visits: 1000, Conversions: 10, Revenue: 200}, 50, 500)
	if decision.Recommendation != "scale" {
		t.Fatalf("got %s", decision.Recommendation)
	}
}

// isolated time helper keeps tests obvious
func timeNow() time.Time { return time.Now().UTC() }
