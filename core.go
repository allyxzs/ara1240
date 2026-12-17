// ARA 1240 Purchasing Manager — core (stdlib only, zero dependencies).
package main

import (
	"fmt"
	"math"
	"sort"
)

type Request struct {
	Item           string  `json:"item"`
	Supplier       string  `json:"supplier"`
	Quantity       float64 `json:"quantity"`
	UnitPrice      float64 `json:"unitPrice"`
	ReferencePrice float64 `json:"referencePrice"`
	LeadDays       float64 `json:"leadDays"`
	Urgency        float64 `json:"urgency"`
	Category       string  `json:"category"`
}
type Input struct {
	Budget   float64   `json:"budget"`
	Requests []Request `json:"requests"`
}
type Item struct {
	Item     string  `json:"item"`
	Supplier string  `json:"supplier"`
	Category string  `json:"category"`
	Total    float64 `json:"total"`
	Savings  float64 `json:"savings"`
	LeadDays float64 `json:"leadDays"`
	Approval string  `json:"approval"`
	Risk     string  `json:"risk"`
}
type Summary struct {
	Requests            int     `json:"requests"`
	TotalSpend          float64 `json:"totalSpend"`
	TotalSavings        float64 `json:"totalSavings"`
	BudgetUsePct        float64 `json:"budgetUsePct"`
	HighRisk            int     `json:"highRisk"`
	TopSupplierSharePct float64 `json:"topSupplierSharePct"`
	TopSupplier         string  `json:"topSupplier"`
}
type Result struct {
	Summary Summary `json:"summary"`
	Items   []Item  `json:"items"`
}

func r2(x float64) float64 { return math.Round(x*100) / 100 }

func approvalTier(total float64) string {
	switch {
	case total < 1000:
		return "auto"
	case total < 10000:
		return "manager"
	default:
		return "director"
	}
}
func leadRisk(urgency, leadDays float64) string {
	switch {
	case leadDays >= 21 || (urgency >= 4 && leadDays >= 14):
		return "high"
	case leadDays >= 10 || (urgency >= 4 && leadDays >= 7):
		return "medium"
	default:
		return "low"
	}
}
func Review(in Input) (Result, error) {
	if len(in.Requests) == 0 {
		return Result{}, fmt.Errorf("requests must be a non-empty array")
	}
	if in.Budget < 0 {
		return Result{}, fmt.Errorf("budget must be >= 0")
	}
	var items []Item
	bySupplier := map[string]float64{}
	var spend, savings float64
	high := 0
	for _, r := range in.Requests {
		if r.Item == "" || r.Supplier == "" {
			return Result{}, fmt.Errorf("each request needs item and supplier")
		}
		if r.Quantity <= 0 || r.UnitPrice < 0 || r.ReferencePrice < 0 || r.LeadDays < 0 {
			return Result{}, fmt.Errorf("%s: quantity > 0 and prices/leadDays >= 0", r.Item)
		}
		if r.Urgency < 1 || r.Urgency > 5 {
			return Result{}, fmt.Errorf("%s: urgency must be 1-5", r.Item)
		}
		total := r2(r.Quantity * r.UnitPrice)
		save := r2(r.Quantity * (r.ReferencePrice - r.UnitPrice))
		risk := leadRisk(r.Urgency, r.LeadDays)
		if risk == "high" {
			high++
		}
		spend += total
		savings += save
		bySupplier[r.Supplier] += total
		items = append(items, Item{Item: r.Item, Supplier: r.Supplier, Category: r.Category,
			Total: total, Savings: save, LeadDays: r.LeadDays,
			Approval: approvalTier(total), Risk: risk})
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Total > items[j].Total })
	top, topShare := "", 0.0
	for name, v := range bySupplier {
		if spend > 0 && v/spend*100 > topShare {
			top, topShare = name, v/spend*100
		}
	}
	budgetUse := 0.0
	if in.Budget > 0 {
		budgetUse = spend / in.Budget * 100
	}
	return Result{Summary: Summary{Requests: len(items), TotalSpend: r2(spend),
		TotalSavings: r2(savings), BudgetUsePct: r2(budgetUse), HighRisk: high,
		TopSupplierSharePct: r2(topShare), TopSupplier: top}, Items: items}, nil
}

var DemoInput = Input{Budget: 50000, Requests: []Request{
	{Item: "Bearing kit 6205", Supplier: "NordParts", Quantity: 40, UnitPrice: 85, ReferencePrice: 110, LeadDays: 12, Urgency: 4, Category: "Parts"},
	{Item: "Cutting inserts", Supplier: "ToolWorks", Quantity: 200, UnitPrice: 18, ReferencePrice: 22, LeadDays: 7, Urgency: 3, Category: "Tools"},
	{Item: "Safety gloves (box)", Supplier: "SafeSupply", Quantity: 60, UnitPrice: 24, ReferencePrice: 24, LeadDays: 5, Urgency: 2, Category: "Safety"},
	{Item: "Hydraulic hose set", Supplier: "NordParts", Quantity: 8, UnitPrice: 640, ReferencePrice: 720, LeadDays: 24, Urgency: 5, Category: "Parts"},
	{Item: "Office paper A4", Supplier: "PaperCo", Quantity: 100, UnitPrice: 9, ReferencePrice: 11, LeadDays: 3, Urgency: 1, Category: "Office"},
	{Item: "Torque wrench", Supplier: "ToolWorks", Quantity: 6, UnitPrice: 420, ReferencePrice: 390, LeadDays: 15, Urgency: 4, Category: "Tools"},
	{Item: "PLC module", Supplier: "VoltEdge", Quantity: 4, UnitPrice: 2850, ReferencePrice: 3200, LeadDays: 28, Urgency: 5, Category: "Parts"},
}}

func DemoText(lang string) string {
	res, _ := Review(DemoInput)
	title := "ARA 1240 · Purchasing Manager — demo (fictional requests, 2026-12-17)"
	if lang == "pt" {
		title = "ARA 1240 · Gestor de Compras — demo (pedidos fictícios, 2026-12-17)"
	} else if lang == "es" {
		title = "ARA 1240 · Gestor de Compras — demo (solicitudes ficticias, 2026-12-17)"
	}
	out := fmt.Sprintf("%s\nRequests: %d · Total spend: $%.0f · Savings vs ref: $%.0f · Budget used: %.2f%% · High risk: %d · Top supplier: %s (%.1f%%)",
		title, res.Summary.Requests, res.Summary.TotalSpend, res.Summary.TotalSavings,
		res.Summary.BudgetUsePct, res.Summary.HighRisk, res.Summary.TopSupplier, res.Summary.TopSupplierSharePct)
	for _, i := range res.Items {
		out += fmt.Sprintf("\n  %-22s %-12s total $%8.0f  savings $%7.0f  lead %.0fd  %s  risk %s",
			i.Item, i.Supplier, i.Total, i.Savings, i.LeadDays, i.Approval, i.Risk)
	}
	return out
}
