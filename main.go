package main

import (
	"fmt"
	"sort"
	"strings"
	"sync"
)

type TextJob struct {
	ID   int
	Text string
}

type TextResult struct {
	JobId     int
	WordCount int
	Words     map[string]int
}

type WordStats struct {
	TextStat int
	WordStat int
	Words    map[string]int
}

func NewWordStats() *WordStats {
	return &WordStats{
		Words: make(map[string]int),
	}
}

func ProcessText(job TextJob) TextResult {
	textArray := strings.Fields(job.Text)

	textResult := TextResult{
		JobId:     job.ID,
		WordCount: len(textArray),
		Words:     make(map[string]int),
	}

	for _, word := range textArray {
		word = strings.ToLower(word)
		word = strings.Trim(word, ".,!?;:")

		textResult.Words[word]++
	}

	return textResult
}

func (ws *WordStats) AddResult(result TextResult) {
	ws.TextStat++
	ws.WordStat += result.WordCount

	for word, count := range result.Words {
		ws.Words[word] += count
	}
}

func (ws *WordStats) Print() {
	fmt.Println("Текстов обработано:", ws.TextStat)
	fmt.Println("Общее количество слов:", ws.WordStat)
	fmt.Println("Статистика слов:")

	keys := make([]string, 0, len(ws.Words))

	for key := range ws.Words {
		keys = append(keys, key)
	}

	sort.Strings(keys)

	for _, key := range keys {
		fmt.Println(key, ws.Words[key])
	}
}

func main() {
	var mu sync.Mutex
	var wg sync.WaitGroup

	jobs := []TextJob{
		{ID: 1, Text: "Это первое предложение, оно тестовое."},
		{ID: 2, Text: "Второе предложение немного короче!"},
		{ID: 3, Text: "Здесь написано третье предложение"},
		{ID: 4, Text: "Это последнее предложение"},
		{ID: 5, Text: "Еще один текст, дополнительный"},
	}

	newWordStats := NewWordStats()

	for _, job := range jobs {
		wg.Add(1)

		go func(job TextJob) {
			result := ProcessText(job)

			mu.Lock()
			newWordStats.AddResult(result)
			defer mu.Unlock()

			defer wg.Done()
		}(job)
	}

	wg.Wait()

	newWordStats.Print()
}
