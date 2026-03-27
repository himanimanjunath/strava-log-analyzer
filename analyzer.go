package main 

import (
	"fmt"
	"math"
	"sort"
)

const (
	topN = 5
	gbPerShard = 30.0
)

func printLargestIndexes(indexes []Index){
	sorted := make([]Index, len(indexes))
	copy(sorted, indexes)

	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].SizeGB > sorted[j].SizeGB
	})

	fmt.Printf("\nTop %d Largest Indexes by Size\n", topN)
	for i := 0; i < topN && i < len(sorted); i++ {
		idx := sorted[i]
		fmt.Printf("%d. %s - %.2f GB (%d shards)\n", 
			i+1, idx.Name, idx.SizeGB, idx.Shards)
	}
}

func printMostShards(indexes []Index) {
	sorted := make([]Index, len(indexes))
	copy(sorted, indexes)
	
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Shards > sorted[j].Shards
	})

	fmt.Printf("\nTop %d Largest Indexes by Shard Count\n", topN)
	for i := 0; i < topN && i < len(sorted); i++ {
		idx := sorted[i]
		fmt.Printf("%d. %s - %d shards (%.2f GB)\n", 
			i+1, idx.Name, idx.Shards, idx.SizeGB)
	}
}

func printLeastBalanced(indexes []Index) {
	//offender inherits Name, SizeGB, Shards 
	type offender struct {
		Index
		ratio       float64
		recommended int
	}

	var offenders []offender 

	for _, idx := range indexes {

		//avoid division by zero
		if idx.Shards == 0 {
			continue
		}

		ratio := idx.SizeGB / float64(idx.Shards) //current GB per shard 

		recommended := int(math.Ceil(idx.SizeGB / gbPerShard)) //ideal shard count

		//collect least balanced (under-sharded) indexes
		if recommended > idx.Shards {
			offenders = append(offenders, offender{
				Index:       idx,
				ratio:       ratio,
				recommended: recommended,
			})
		}
	}

	//sort by worst imbalance first (highest GB per shard)
	sort.Slice(offenders, func(i, j int) bool {
		return offenders[i].ratio > offenders[j].ratio
	})

	fmt.Printf("\nTop %d Least Balanced Indexes\n", topN)
	for i := 0; i < topN && i < len(offenders); i++ {
		o := offenders[i]
		fmt.Printf("%d. %s - %.2f GB, %d shards (%.2f GB/shard) → recommended: %d shards\n",
			i+1,
			o.Name,
			o.SizeGB,
			o.Shards,
			o.ratio,
			o.recommended,
		)
	}
}