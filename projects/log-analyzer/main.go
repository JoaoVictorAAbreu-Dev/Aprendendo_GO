package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"
)

func main() {
	var path string
	var top int

	flag.StringVar(&path, "file", "", "caminho do arquivo de log")
	flag.IntVar(&top, "top", 5, "quantidade de palavras mais frequentes")
	flag.Parse()

	if strings.TrimSpace(path) == "" {
		fmt.Fprintln(os.Stderr, "uso: go run . -file <arquivo> [-top 5]")
		os.Exit(1)
	}

	file, err := os.Open(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
	defer file.Close()

	stats := analyze(file, top)
	printStats(stats)
}

type Stats struct {
	Lines      int
	Words      int
	Levels     map[string]int
	TopWords   []WordCount
	FileName   string
	UniqueWordN int
}

type WordCount struct {
	Word  string
	Count int
}

func analyze(file *os.File, top int) Stats {
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 1024), 1024*1024)

	levels := map[string]int{
		"info":  0,
		"warn":  0,
		"error": 0,
	}
	wordFreq := make(map[string]int)
	totalWords := 0
	lines := 0

	for scanner.Scan() {
		lines++
		line := strings.ToLower(scanner.Text())
		words := splitWords(line)
		totalWords += len(words)

		for _, word := range words {
			wordFreq[word]++
		}

		switch {
		case strings.Contains(line, "error"):
			levels["error"]++
		case strings.Contains(line, "warn"):
			levels["warn"]++
		case strings.Contains(line, "info"):
			levels["info"]++
		}
	}

	ordered := make([]WordCount, 0, len(wordFreq))
	for word, count := range wordFreq {
		ordered = append(ordered, WordCount{Word: word, Count: count})
	}

	sort.Slice(ordered, func(i, j int) bool {
		if ordered[i].Count == ordered[j].Count {
			return ordered[i].Word < ordered[j].Word
		}
		return ordered[i].Count > ordered[j].Count
	})

	if top > len(ordered) {
		top = len(ordered)
	}

	return Stats{
		Lines:      lines,
		Words:      totalWords,
		Levels:     levels,
		TopWords:   ordered[:top],
		UniqueWordN: len(wordFreq),
	}
}

func splitWords(line string) []string {
	replacer := strings.NewReplacer(
		".", " ",
		",", " ",
		":", " ",
		";", " ",
		"-", " ",
		"_", " ",
		"[", " ",
		"]", " ",
		"(", " ",
		")", " ",
		"=", " ",
	)

	cleaned := replacer.Replace(line)
	return strings.Fields(cleaned)
}

func printStats(stats Stats) {
	fmt.Printf("linhas: %d\n", stats.Lines)
	fmt.Printf("palavras: %d\n", stats.Words)
	fmt.Printf("palavras unicas: %d\n", stats.UniqueWordN)
	fmt.Printf("info: %d\n", stats.Levels["info"])
	fmt.Printf("warn: %d\n", stats.Levels["warn"])
	fmt.Printf("error: %d\n", stats.Levels["error"])
	fmt.Println("top palavras:")
	for _, item := range stats.TopWords {
		fmt.Printf("- %s: %d\n", item.Word, item.Count)
	}
}

