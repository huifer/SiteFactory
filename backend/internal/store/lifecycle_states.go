package store

import "fmt"

var validTransitions = map[string]map[string]bool{
	"idea":     {"research": true, "killed": true},
	"research": {"approved": true, "idea": true, "killed": true},
	"approved": {"building": true, "research": true, "killed": true},
	"building": {"launched": true, "approved": true, "killed": true},
	"launched": {"growth": true, "hold": true, "killed": true},
	"growth":   {"scale": true, "hold": true, "killed": true},
	"scale":    {"growth": true, "hold": true, "killed": true},
	"hold":     {"growth": true, "scale": true, "killed": true},
	"killed":   {"research": true},
}

func validateTransitionInStore(from, to string) error {
	if from == to || validTransitions[from][to] {
		return nil
	}
	return fmt.Errorf("invalid lifecycle transition %q -> %q", from, to)
}
