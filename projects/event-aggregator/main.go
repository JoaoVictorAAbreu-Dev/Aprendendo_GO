package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"time"
)

type Event struct {
	Type      string    `json:"type"`
	User      string    `json:"user"`
	Source    string    `json:"source"`
	Value     float64   `json:"value"`
	Timestamp time.Time `json:"timestamp"`
}

type Report struct {
	TotalEvents   int               `json:"total_events"`
	Types         map[string]int    `json:"types"`
	Sources       map[string]int    `json:"sources"`
	Users         map[string]int    `json:"users"`
	SumValue      float64           `json:"sum_value"`
	AverageValue   float64          `json:"average_value"`
	TopType       string            `json:"top_type"`
	EarliestEvent time.Time         `json:"earliest_event,omitempty"`
	LatestEvent   time.Time         `json:"latest_event,omitempty"`
}

func main() {
	var inputPath string
	var pretty bool

	flag.StringVar(&inputPath, "file", "", "jsonl file, defaults to stdin")
	flag.BoolVar(&pretty, "pretty", true, "pretty print output")
	flag.Parse()

	var reader io.Reader = os.Stdin
	if inputPath != "" {
		file, err := os.Open(inputPath)
		if err != nil {
			exitErr(err)
		}
		defer file.Close()
		reader = file
	}

	report, err := aggregate(reader)
	if err != nil {
		exitErr(err)
	}

	if pretty {
		printPretty(report)
		return
	}
	printJSON(report)
}

func aggregate(r io.Reader) (Report, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 1024), 1024*1024)

	report := Report{
		Types:   make(map[string]int),
		Sources: make(map[string]int),
		Users:   make(map[string]int),
	}

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		var event Event
		if err := json.Unmarshal([]byte(line), &event); err != nil {
			return Report{}, fmt.Errorf("evento invalido: %w", err)
		}
		if event.Type == "" {
			return Report{}, fmt.Errorf("evento sem type: %s", line)
		}

		report.TotalEvents++
		report.Types[event.Type]++
		if event.Source != "" {
			report.Sources[event.Source]++
		}
		if event.User != "" {
			report.Users[event.User]++
		}
		report.SumValue += event.Value

		if event.Timestamp.IsZero() {
			event.Timestamp = time.Now().UTC()
		}
		if report.EarliestEvent.IsZero() || event.Timestamp.Before(report.EarliestEvent) {
			report.EarliestEvent = event.Timestamp
		}
		if report.LatestEvent.IsZero() || event.Timestamp.After(report.LatestEvent) {
			report.LatestEvent = event.Timestamp
		}
	}
	if err := scanner.Err(); err != nil {
		return Report{}, err
	}

	if report.TotalEvents > 0 {
		report.AverageValue = report.SumValue / float64(report.TotalEvents)
		report.TopType = topKey(report.Types)
	}

	return report, nil
}

func topKey(values map[string]int) string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	var (
		topKey   string
		topCount int
	)
	for _, key := range keys {
		if values[key] > topCount {
			topKey = key
			topCount = values[key]
		}
	}
	return topKey
}

func printPretty(report Report) {
	fmt.Printf("total events: %d\n", report.TotalEvents)
	fmt.Printf("sum value: %.2f\n", report.SumValue)
	fmt.Printf("average value: %.2f\n", report.AverageValue)
	fmt.Printf("top type: %s\n", report.TopType)
	fmt.Printf("earliest: %s\n", report.EarliestEvent.Format(time.RFC3339))
	fmt.Printf("latest: %s\n", report.LatestEvent.Format(time.RFC3339))
	printMap("types", report.Types)
	printMap("sources", report.Sources)
	printMap("users", report.Users)
}

func printMap(name string, values map[string]int) {
	fmt.Println(name + ":")
	if len(values) == 0 {
		fmt.Println("  - none")
		return
	}

	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	for _, key := range keys {
		fmt.Printf("  - %s: %d\n", key, values[key])
	}
}

func printJSON(report Report) {
	data, _ := json.MarshalIndent(report, "", "  ")
	fmt.Println(string(data))
}

func exitErr(err error) {
	fmt.Fprintln(os.Stderr, "erro:", err)
	os.Exit(1)
}

