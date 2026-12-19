package power

import "testing"

func TestParsePowercfgList(t *testing.T) {
	sample := `
Existing Power Schemes (* Active)
-----------------------------------
Power Scheme GUID: 381b4222-f694-41f0-9685-ff5bb260df2e  (Balanced) *
Power Scheme GUID: 8c5e7fda-e8bf-4a96-9a85-a6e23a8c635c  (High performance)
Power Scheme GUID: e9a42b02-d5df-448d-aa00-03f14749eb61  (Ultimate Performance)
`
	plans := ParsePowercfgList(sample)
	if len(plans) != 3 {
		t.Fatalf("expected 3 plans, got %d", len(plans))
	}
	if !plans[0].Active || plans[0].Name != "Balanced" {
		t.Fatalf("unexpected first plan: %+v", plans[0])
	}
	if plans[1].Active || plans[1].GUID != "8c5e7fda-e8bf-4a96-9a85-a6e23a8c635c" {
		t.Fatalf("unexpected second plan: %+v", plans[1])
	}
}
