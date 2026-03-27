package main

import (
	"strconv"
)

//parseEntries aggregates raw IndexInfo entries by name and returns Index values (cleaned)
func parseEntries(entries []IndexInfo) []Index {
	type aggregate struct {
		sizeBytes float64
		shards    int
	}

	//map to aggregate totals by index name across multiple days
	agg := make(map[string]*aggregate)

	for _, e := range entries {

		sizeBytes, err := strconv.ParseFloat(e.SizeStr, 64)
		if err != nil {
			continue
		}

		shards, err := strconv.Atoi(e.ShardStr)
		if err != nil {
			continue
		}
		
		//skip bad data (avoid skewed results)
		if sizeBytes <= 0 || shards <= 0 {
			continue 
		}

		if existing, ok := agg[e.Index]; ok {
			existing.sizeBytes += sizeBytes
			existing.shards += shards 
		} else {
			agg[e.Index] = &aggregate{
				sizeBytes: sizeBytes,
				shards: shards, 
			}
		}
	}

	var indexes []Index

	for name, a := range agg { 
		indexes = append(indexes, Index{ 
			Name:    name, 
			SizeGB:  a.sizeBytes / bytesPerGB, 
			Shards:  a.shards,
		})
	}

	return indexes
}