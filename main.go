package main 

import (
	"log"
	flag "github.com/spf13/pflag"
)

const bytesPerGB = 1_073_741_824.0

//raw JSON from API
type IndexInfo struct {
	Index 		string 	`json:"index"`
	SizeStr 	string 	`json:"pri.store.size"`
	ShardStr 	string 	`json:"pri"`
}

//cleaned data
type Index struct {
	Name 	string
	SizeGB 	float64
	Shards 	int
}

func main() {
	endpoint := flag.String("endpoint", "", "Logging endpoint")
	debug := flag.Bool("debug", false, "Debug flag used to run locally")
	days := flag.Int("days", 7, "Number of days of data to parse")
	flag.Parse()

	if !*debug && *endpoint == "" {
		log.Fatalln("Endpoint required when not in debug mode")
	}

	data, err := loadData(*debug, *endpoint, *days)
	if err != nil {
	    log.Fatalf("Failed to load data: %v", err)
	}

	indexes := parseEntries(data)

	printLargestIndexes(indexes)
	printMostShards(indexes)
	printLeastBalanced(indexes)
}

func loadData(debug bool, endpoint string, days int) ([]IndexInfo, error) {
	if debug {
		return getDataFromFile("indexes.json")
	}
	return getDataFromServer(endpoint, days)
}