package comparison

import (
	"encoding/csv"
	"io"
	"strconv"
)

// WriteCSV writes one summary row per provider for the selected window.
// Cost breakdown columns describe one month of the steady-state allocation.
func WriteCSV(w io.Writer, results []ComparisonResult, window Window) error {
	out := csv.NewWriter(w)
	header := []string{"provider", "service", "region", "start_month", "end_month",
		"window_total_usd", "average_monthly_usd", "compute_monthly_usd", "storage_monthly_usd",
		"transfer_monthly_usd", "fixed_fee_monthly_usd", "discount_monthly_usd", "is_cheapest"}
	if err := out.Write(header); err != nil {
		return err
	}
	number := func(n float64) string { return strconv.FormatFloat(n, 'g', -1, 64) }
	for _, r := range results {
		b := r.Breakdown
		row := []string{r.Provider, r.Service, r.Region, strconv.Itoa(window.StartMonth), strconv.Itoa(window.EndMonth),
			number(r.Total36MonthCost), number(r.AverageMonthly), number(b.ComputeCost), number(b.StorageCost),
			number(b.DataTransferCost), number(b.FixedFeeCost), number(b.Discounts), strconv.FormatBool(r.IsCheapest)}
		if err := out.Write(row); err != nil {
			return err
		}
	}
	out.Flush()
	return out.Error()
}
