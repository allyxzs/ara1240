package main

import (
	"strings"
	"testing"
)

func TestTotalsSavingsTiersRisk(t *testing.T) {
	res, err := Review(Input{Budget: 10000, Requests: []Request{
		{Item: "A", Supplier: "S1", Quantity: 10, UnitPrice: 50, ReferencePrice: 60, LeadDays: 3, Urgency: 1, Category: "Parts"},
		{Item: "B", Supplier: "S2", Quantity: 2, UnitPrice: 6000, ReferencePrice: 6000, LeadDays: 25, Urgency: 5, Category: "Parts"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if res.Summary.TotalSpend != 12500 || res.Summary.TotalSavings != 100 {
		t.Fatalf("spend/savings: %+v", res.Summary)
	}
	if res.Summary.BudgetUsePct != 125 {
		t.Fatalf("budget use %v", res.Summary.BudgetUsePct)
	}
	byItem := map[string]Item{}
	for _, i := range res.Items {
		byItem[i.Item] = i
	}
	if byItem["A"].Approval != "auto" || byItem["A"].Risk != "low" {
		t.Fatalf("A: %+v", byItem["A"])
	}
	if byItem["B"].Approval != "director" || byItem["B"].Risk != "high" {
		t.Fatalf("B: %+v", byItem["B"])
	}
	if res.Summary.TopSupplier != "S2" {
		t.Fatalf("top supplier %s", res.Summary.TopSupplier)
	}
}
func TestDemoDeterministicAndChart(t *testing.T) {
	if DemoText("en") != DemoText("en") {
		t.Fatal("demo not deterministic")
	}
	if !strings.Contains(DemoText("pt"), "Gestor de Compras") || !strings.Contains(DemoText("es"), "Gestor de Compras") {
		t.Fatal("localized demo titles")
	}
	if ChartSVG() != ChartSVG() || !strings.Contains(ChartSVG(), "ARA 1240") {
		t.Fatal("chart")
	}
	res, _ := Review(DemoInput)
	if res.Summary.Requests != 7 || res.Summary.HighRisk != 3 {
		t.Fatalf("demo summary %+v", res.Summary)
	}
}
func TestValidation(t *testing.T) {
	if _, err := Review(Input{}); err == nil {
		t.Fatal("empty requests must fail")
	}
	if _, err := Review(Input{Requests: []Request{{Item: "A", Supplier: "S", Quantity: 1, Urgency: 9}}}); err == nil {
		t.Fatal("urgency out of range must fail")
	}
}
