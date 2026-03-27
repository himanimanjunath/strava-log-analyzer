package main

import (
	"encoding/json"
	"os"
	"fmt"
	"net/http"
	"time"
)

func getDataFromFile(path string) ([]IndexInfo, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()	

	var entries []IndexInfo

	//decode JSON file into entries 
	if err := json.NewDecoder(file).Decode(&entries); err != nil {
		return nil, err
	}

	return entries, nil
}

var httpClient = &http.Client{
	Timeout: 10 * time.Second,
}

func getDataFromServer(endpoint string, days int) ([]IndexInfo, error) {
	var all []IndexInfo

	now := time.Now().UTC()

	for i := 0; i < days; i++ {
		day := now.AddDate(0, 0, -i)

		year := day.Year()
		month := int(day.Month())
		dayNum := day.Day()

		url := fmt.Sprintf(
			"https://%s/_cat/indices/*%d*%02d*%02d?v&h=index,pri.store.size,pri&format=json&bytes=b",
			endpoint,
			year,
			month,
			dayNum,
		)

		entries, err := fetchDay(url)
		if err != nil {
			//don’t fail whole run; log and continue
			fmt.Printf("warning: failed for %s: %v\n", url, err)
			continue
		}

		all = append(all, entries...)
	}

	return all, nil
}

//fetchDay handles single HTTP request + decode for one day's data
func fetchDay(url string) ([]IndexInfo, error) {
	resp, err := httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("http get: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("bad status: %d", resp.StatusCode)
	}

	var entries []IndexInfo
	if err := json.NewDecoder(resp.Body).Decode(&entries); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	return entries, nil
}