//go:build ignore

package main

import (
	"fmt"
	"cloud-price-compare/backend/models"
)

func main() {
	db, err := models.InitDB("../data/cloud-prices.db")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	var count int64
	db.Model(&models.ComputeInstance{}).Where("vendor = ?", "aws").Count(&count)
	fmt.Printf("AWS Compute Instances: %d\n", count)

	var instances []models.ComputeInstance
	db.Model(&models.ComputeInstance{}).Where("vendor = ?", "aws").Select("DISTINCT region").Find(&instances)
	fmt.Printf("AWS Regions: %d\n", len(instances))
	for _, inst := range instances {
		fmt.Printf("  - %s: %s\n", inst.Region, inst.RegionNameCN)
	}
}
