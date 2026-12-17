package main

import (
	"fmt"
	"math"
	"sort"
)

// Shop is one month of small-shop numbers supplied by the owner.
type Shop struct {
	Name            string  `json:"name"`
	MonthlyRevenue  float64 `json:"monthly_revenue"`
	GrossMarginPct  float64 `json:"gross_margin_pct"`
	FixedCosts      float64 `json:"fixed_costs"`
	VisitorsMonth   int     `json:"visitors_month"`
	ConversionPct   float64 `json:"conversion_pct"`
	AvgTicket       float64 `json:"avg_ticket"`
	StockDays       float64 `json:"stock_days"`
	StockoutPct     float64 `json:"stockout_pct"`
	CheckoutWaitMin float64 `json:"checkout_wait_min"`
	Staff           int     `json:"staff"`
	ReturnPct       float64 `json:"return_pct"`
	RepeatPct       float64 `json:"repeat_pct"`
}

// Dimensions holds a 0-100 health score per area of the shop.
type Dimensions struct {
	Funnel  float64 `json:"funnel"`
	Margin  float64 `json:"margin"`
	Costs   float64 `json:"costs"`
	Stock   float64 `json:"stock"`
	Service float64 `json:"service"`
	Loyalty float64 `json:"loyalty"`
}

// Bottleneck is a weak dimension (score < 60) with a concrete suggestion
// code and a rough monthly gross-gain estimate if it improves.
type Bottleneck struct {
	Dimension          string  `json:"dimension"`
	Score              float64 `json:"score"`
	Severity           float64 `json:"severity"`
	Priority           string  `json:"priority"` // high|medium|low
	Suggestion         string  `json:"suggestion"`
	EstimatedGainMonth float64 `json:"estimated_gain_month"`
}

type ShopReport struct {
	Name               string       `json:"name"`
	Health             float64      `json:"health"`
	Status             string       `json:"status"` // healthy|watch|strained|critical
	Dimensions         Dimensions   `json:"dimensions"`
	WorstDimension     string       `json:"worst_dimension"`
	OperatingResult    float64      `json:"operating_result"`
	OperatingMarginPct float64      `json:"operating_margin_pct"`
	FixedCostRatioPct  float64      `json:"fixed_cost_ratio_pct"`
	CustomersMonth     int          `json:"customers_month"`
	RevenuePerStaff    float64      `json:"revenue_per_staff"`
	RevenuePerVisitor  float64      `json:"revenue_per_visitor"`
	ConversionPct      float64      `json:"conversion_pct"`
	CheckoutWaitMin    float64      `json:"checkout_wait_min"`
	StockDays          float64      `json:"stock_days"`
	Bottlenecks        []Bottleneck `json:"bottlenecks"`
}

type Summary struct {
	Agent              string       `json:"agent"`
	Date               string       `json:"date"`
	Count              int          `json:"count"`
	AvgHealth          float64      `json:"avg_health"`
	WorstShop          string       `json:"worst_shop"`
	TopBottleneck      string       `json:"top_bottleneck"`
	BottleneckTotal    int          `json:"bottleneck_total"`
	TotalEstimatedGain float64      `json:"total_estimated_gain_month"`
	Reports            []ShopReport `json:"reports"`
}

func clamp100(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }
func round2(v float64) float64 { return math.Round(v*100) / 100 }

// HealthStatus classifies the overall score.
func HealthStatus(health float64) string {
	switch {
	case health >= 75:
		return "healthy"
	case health >= 55:
		return "watch"
	case health >= 40:
		return "strained"
	default:
		return "critical"
	}
}

// ScoreDimensions grades each area 0-100 against small-shop reference targets:
// conversion 35%, gross margin 40%, fixed costs 25% of revenue, 25 stock days,
// no stockouts, 3 min checkout wait, no returns, 45% repeat customers.
func ScoreDimensions(s Shop) Dimensions {
	fixedRatio := s.FixedCosts / s.MonthlyRevenue * 100
	return Dimensions{
		Funnel: round1(0.7*clamp100(s.ConversionPct/35*100) + 0.3*clamp100(s.RepeatPct/45*100)),
		Margin: round1(clamp100(s.GrossMarginPct / 40 * 100)),
		Costs:  round1(clamp100((60 - fixedRatio) / 35 * 100)),
		Stock: round1(0.55*clamp100((95-s.StockDays)/70*100) +
			0.45*clamp100((15-s.StockoutPct)/15*100)),
		Service: round1(0.7*clamp100((14-s.CheckoutWaitMin)/11*100) +
			0.3*clamp100((12-s.ReturnPct)/12*100)),
		Loyalty: round1(clamp100(s.RepeatPct / 45 * 100)),
	}
}

var dimensionOrder = []string{"funnel", "margin", "costs", "stock", "service", "loyalty"}

var suggestionFor = map[string]string{
	"funnel":  "raise_conversion",
	"margin":  "renegotiate_suppliers",
	"costs":   "cut_fixed_costs",
	"stock":   "trim_slow_stock",
	"service": "speed_checkout",
	"loyalty": "build_loyalty",
}

func dimensionScore(d Dimensions, name string) float64 {
	switch name {
	case "funnel":
		return d.Funnel
	case "margin":
		return d.Margin
	case "costs":
		return d.Costs
	case "stock":
		return d.Stock
	case "service":
		return d.Service
	default:
		return d.Loyalty
	}
}

// estimatedGain is a rough, documented heuristic of monthly gross gain:
// funnel +2pp conversion, margin +2pp, costs -5% fixed, stock halving
// stockout lost sales, service +3% revenue, loyalty +5% revenue
// (revenue gains counted at gross margin).
func estimatedGain(dim string, s Shop) float64 {
	margin := s.GrossMarginPct / 100
	switch dim {
	case "funnel":
		return round2(float64(s.VisitorsMonth) * 0.02 * s.AvgTicket * margin)
	case "margin":
		return round2(s.MonthlyRevenue * 0.02)
	case "costs":
		return round2(s.FixedCosts * 0.05)
	case "stock":
		if s.StockoutPct >= 100 {
			return 0
		}
		lost := s.MonthlyRevenue * s.StockoutPct / (100 - s.StockoutPct)
		return round2(lost * 0.5 * margin)
	case "service":
		return round2(s.MonthlyRevenue * 0.03 * margin)
	default: // loyalty
		return round2(s.MonthlyRevenue * 0.05 * margin)
	}
}

func priorityFor(score float64) string {
	switch {
	case score < 40:
		return "high"
	case score < 50:
		return "medium"
	default:
		return "low"
	}
}

func validateShop(s Shop) error {
	if s.Name == "" {
		return fmt.Errorf("shop without name")
	}
	if s.MonthlyRevenue <= 0 {
		return fmt.Errorf("%s: monthly_revenue must be > 0", s.Name)
	}
	if s.Staff < 1 {
		return fmt.Errorf("%s: staff must be >= 1", s.Name)
	}
	for _, p := range []struct {
		name string
		v    float64
	}{
		{"gross_margin_pct", s.GrossMarginPct}, {"conversion_pct", s.ConversionPct},
		{"stockout_pct", s.StockoutPct}, {"return_pct", s.ReturnPct}, {"repeat_pct", s.RepeatPct},
	} {
		if p.v < 0 || p.v > 100 {
			return fmt.Errorf("%s: %s must be 0-100", s.Name, p.name)
		}
	}
	if s.FixedCosts < 0 || s.VisitorsMonth < 0 || s.AvgTicket < 0 ||
		s.StockDays < 0 || s.CheckoutWaitMin < 0 {
		return fmt.Errorf("%s: negative value", s.Name)
	}
	return nil
}

// Diagnose grades every shop, ranks its bottlenecks by severity and
// summarizes the set. Reports are sorted worst health first.
func Diagnose(shops []Shop) (Summary, error) {
	if len(shops) == 0 {
		return Summary{}, fmt.Errorf("no shops")
	}
	sum := Summary{Agent: "ara1296", Date: "2026-12-17", Count: len(shops)}
	severityByDim := map[string]float64{}
	var healthTotal float64
	for _, s := range shops {
		if err := validateShop(s); err != nil {
			return Summary{}, err
		}
		d := ScoreDimensions(s)
		health := round1(0.20*d.Funnel + 0.20*d.Margin + 0.15*d.Costs +
			0.20*d.Stock + 0.15*d.Service + 0.10*d.Loyalty)
		grossProfit := s.MonthlyRevenue * s.GrossMarginPct / 100
		result := grossProfit - s.FixedCosts
		rep := ShopReport{
			Name:               s.Name,
			Health:             health,
			Status:             HealthStatus(health),
			Dimensions:         d,
			OperatingResult:    round2(result),
			OperatingMarginPct: round1(result / s.MonthlyRevenue * 100),
			FixedCostRatioPct:  round1(s.FixedCosts / s.MonthlyRevenue * 100),
			CustomersMonth:     int(math.Round(float64(s.VisitorsMonth) * s.ConversionPct / 100)),
			RevenuePerStaff:    round2(s.MonthlyRevenue / float64(s.Staff)),
			ConversionPct:      s.ConversionPct,
			CheckoutWaitMin:    s.CheckoutWaitMin,
			StockDays:          s.StockDays,
			Bottlenecks:        []Bottleneck{},
		}
		if s.VisitorsMonth > 0 {
			rep.RevenuePerVisitor = round2(s.MonthlyRevenue / float64(s.VisitorsMonth))
		}
		worst := dimensionOrder[0]
		for _, dim := range dimensionOrder {
			score := dimensionScore(d, dim)
			if score < dimensionScore(d, worst) {
				worst = dim
			}
			if score < 60 {
				b := Bottleneck{
					Dimension:          dim,
					Score:              score,
					Severity:           round1(100 - score),
					Priority:           priorityFor(score),
					Suggestion:         suggestionFor[dim],
					EstimatedGainMonth: estimatedGain(dim, s),
				}
				rep.Bottlenecks = append(rep.Bottlenecks, b)
				severityByDim[dim] += b.Severity
				sum.TotalEstimatedGain += b.EstimatedGainMonth
				sum.BottleneckTotal++
			}
		}
		rep.WorstDimension = worst
		sort.SliceStable(rep.Bottlenecks, func(i, j int) bool {
			return rep.Bottlenecks[i].Severity > rep.Bottlenecks[j].Severity
		})
		sum.Reports = append(sum.Reports, rep)
		healthTotal += health
	}
	sort.SliceStable(sum.Reports, func(i, j int) bool {
		return sum.Reports[i].Health < sum.Reports[j].Health
	})
	sum.AvgHealth = round1(healthTotal / float64(len(shops)))
	sum.WorstShop = sum.Reports[0].Name
	sum.TotalEstimatedGain = round2(sum.TotalEstimatedGain)
	best := 0.0
	for _, dim := range dimensionOrder {
		if severityByDim[dim] > best {
			best = severityByDim[dim]
			sum.TopBottleneck = dim
		}
	}
	return sum, nil
}

// DemoShops is the deterministic, fictional demo set (2026-12-17).
func DemoShops() []Shop {
	return []Shop{
		{"Corner Bakery", 48200, 38, 13900, 9200, 34, 15.40, 18, 2, 4, 6, 1, 46},
		{"Atelier Flor", 21400, 29, 9800, 3100, 18, 38.40, 72, 9, 6, 3, 4, 22},
		{"Mercado Bairro", 96500, 21, 24100, 15800, 46, 13.30, 34, 7, 11, 9, 2, 38},
		{"Papelaria Central", 15800, 33, 7600, 4200, 12, 31.30, 96, 12, 3, 2, 6, 15},
		{"Loja do Porto", 33700, 26, 11200, 5600, 24, 25.10, 48, 5, 8, 4, 8, 28},
	}
}
