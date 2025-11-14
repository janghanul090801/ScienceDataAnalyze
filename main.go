package main

import (
	"encoding/csv"
	"fmt"
	"github.com/wcharczuk/go-chart/v2"
	"log"
	"os"
	"strconv"
	"strings"
)

func main() {
	// hotNight()
	exploHot()
}

func exploHot() {
	file, err := os.Open("exploHot.csv")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	reader := csv.NewReader(file)

	records, err := reader.ReadAll()
	if err != nil {
		log.Fatal(err)
	}

	type MonthData struct {
		Year  int
		Value float64
	}

	yearMap := map[int]float64{}

	for i, record := range records {
		if i == 0 {
			continue // header
		}
		parts := strings.Split(record[0], "-")
		year, _ := strconv.Atoi(parts[1])
		year += 2000
		value := 0.0
		if record[1] != "" {
			value, _ = strconv.ParseFloat(record[1], 64)
		}
		yearMap[year] += value
	}

	// xValues, yValues 정렬
	var xValues []float64
	var yValues []float64
	for year := 2005; year <= 2025; year++ {
		xValues = append(xValues, float64(year))
		yValues = append(yValues, yearMap[year])
	}

	var ticks []chart.Tick
	for _, x := range xValues {
		ticks = append(ticks, chart.Tick{
			Value: x,
			Label: fmt.Sprintf("%d", int(x)),
		})
	}

	ticks = ticks[:len(ticks)-1]
	yValues = yValues[:len(yValues)-1]
	xValues = xValues[:len(xValues)-1]

	graph := chart.Chart{
		Title: "number of heat wave day",
		XAxis: chart.XAxis{
			Name:  "Years",
			Ticks: ticks,
		},
		YAxis: chart.YAxis{
			Name: "heat waves",
			Range: &chart.ContinuousRange{
				Min: 0,
				Max: 50,
			},
		},
		Series: []chart.Series{
			chart.ContinuousSeries{
				XValues: xValues,
				YValues: yValues,
			},
		},
	}

	filename := "output2.png"
	f, err := os.Create(filename)
	if err != nil {
		log.Printf("Failed to create file: %v: %v", filename, err)
		return
	}

	defer f.Close()

	err = graph.Render(chart.PNG, f)
	if err != nil {
		log.Printf("Unable to render graph: %v", err)
		return
	}
}

func hotNight() {
	file, err := os.Open("hot_night.csv")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	reader := csv.NewReader(file)

	records, err := reader.ReadAll()
	if err != nil {
		log.Fatal(err)
	}

	var xValues []float64
	var yValues []float64
	var tmp int

	// 출력
	for i, record := range records {
		if i == 0 {
			continue
		}
		tmp, err = strconv.Atoi(record[0])
		if err != nil {
			log.Fatal(err)
		}
		xValues = append(xValues, float64(tmp))
		tmp, err = strconv.Atoi(record[1])
		if err != nil {
			log.Fatal(err)
		}
		yValues = append(yValues, float64(tmp))
	}

	ticks := []chart.Tick{}
	for _, x := range xValues {
		ticks = append(ticks, chart.Tick{
			Value: x,
			Label: fmt.Sprintf("%d", int(x)),
		})
	}

	graph := chart.Chart{
		Title: "number of tropical nights",
		XAxis: chart.XAxis{
			Name:  "Years",
			Ticks: ticks,
		},
		YAxis: chart.YAxis{
			Name: "Tropical nights",
			Range: &chart.ContinuousRange{
				Min: 0,
				Max: 50,
			},
		},
		Series: []chart.Series{
			chart.ContinuousSeries{
				XValues: xValues,
				YValues: yValues,
			},
		},
	}

	filename := "output.png"
	f, err := os.Create(filename)
	if err != nil {
		log.Printf("Failed to create file: %v: %v", filename, err)
		return
	}

	defer f.Close()

	err = graph.Render(chart.PNG, f)
	if err != nil {
		log.Printf("Unable to render graph: %v", err)
		return
	}
}
