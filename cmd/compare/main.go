package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/rahmankhanjohn/cloud-cost-comparison/pkg/comparison"
)

func main() {
	hours := flag.Float64("hours", 730, "Hours per month per instance")
	transferGB := flag.Float64("transfer", 1000, "Data transfer per month (GB)")
	storageGB := float64(500)
	flag.Float64Var(&storageGB, "storage", 500, "Storage per month (GB)")
	startMonth := flag.Int("start", 1, "Start month (1-36)")
	endMonth := flag.Int("end", 36, "End month (1-36)")
	csvOut := flag.Bool("csv", false, "Write provider comparison as CSV")
	flag.Parse()

	if *startMonth < 1 || *endMonth > 36 {
		fmt.Fprintf(os.Stderr, "start and end months must be within 1-36\n")
		os.Exit(2)
	}
	if *endMonth < *startMonth {
		fmt.Fprintf(os.Stderr, "end month (%d) must be >= start month (%d)\n", *endMonth, *startMonth)
		os.Exit(2)
	}

	alloc := comparison.Allocation{
		HoursPerMonth:  *hours,
		DataTransferGB: *transferGB,
		StorageGB:      storageGB,
	}

	window := comparison.Window{
		StartMonth: *startMonth,
		EndMonth:   *endMonth,
	}

	// Define cloud provider cost models (illustrative rates)
	aws := comparison.NewCostModel("AWS", "EC2 t3.medium", "us-east-1", 0.0416, 0.0, 0.09, 0.023)
	aws.AddDiscountTier(500, 5.0)
	aws.AddDiscountTier(1000, 10.0)
	aws.AddDiscountTier(2000, 15.0)

	gcp := comparison.NewCostModel("GCP", "e2-medium", "us-central1", 0.0344, 0.0, 0.08, 0.020)
	gcp.AddDiscountTier(500, 5.0)
	gcp.AddDiscountTier(1000, 10.0)

	azure := comparison.NewCostModel("Azure", "B2s", "eastus", 0.0396, 0.0, 0.087, 0.018)
	azure.AddDiscountTier(500, 5.0)
	azure.AddDiscountTier(1000, 10.0)

	models := []*comparison.CostModel{aws, gcp, azure}

	results := comparison.CompareProviders(models, alloc, window)
	if *csvOut {
		if err := comparison.WriteCSV(os.Stdout, results, window); err != nil {
			fmt.Fprintf(os.Stderr, "write CSV: %v\n", err)
			os.Exit(1)
		}
		return
	}
	analysis := comparison.SavingsAnalysis(results)

	report := comparison.GenerateReport(results, analysis, window)
	fmt.Println(report)

	os.Exit(0)
}
