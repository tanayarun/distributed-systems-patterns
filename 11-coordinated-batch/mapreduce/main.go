package main

import (
	"fmt"
	"hash/fnv"
	"sort"
	"strings"
	"sync"
	"time"
)

const numReducers = 3

var docs = []string{
	"the quick brown fox jumps over the lazy dog",
	"the dog barks and the fox runs away",
	"a quick fox is a clever fox",
	"the lazy dog sleeps while the quick fox runs",
	"brown dogs and brown foxes are not the same",
}

func hash(s string) uint32 {
	h := fnv.New32a()
	h.Write([]byte(s))
	return h.Sum32()
}

func mapDoc(doc string) []map[string]int {
	parts := make([]map[string]int, numReducers)
	for i := range parts {
		parts[i] = make(map[string]int)
	}
	for _, w := range strings.Fields(strings.ToLower(doc)) {
		parts[hash(w)%numReducers][w]++
	}
	return parts
}

func reduce(r int, mapOutputs [][]map[string]int) map[string]int {
	total := make(map[string]int)
	for _, parts := range mapOutputs {
		for w, c := range parts[r] {
			total[w] += c
		}
	}
	return total
}

func main() {
	mapOutputs := make([][]map[string]int, len(docs))

	var mapWG sync.WaitGroup
	for i, doc := range docs {
		mapWG.Add(1)
		go func(i int, doc string) {
			defer mapWG.Done()
			time.Sleep(time.Duration(len(docs)-i) * 300 * time.Millisecond)
			mapOutputs[i] = mapDoc(doc)
			fmt.Printf("mapper %d finished\n", i)
		}(i, doc)
	}
	mapWG.Wait()
	fmt.Println("--- all mappers finished, reduce phase starts ---")

	reduced := make([]map[string]int, numReducers)
	var reduceWG sync.WaitGroup
	for r := 0; r < numReducers; r++ {
		reduceWG.Add(1)
		go func(r int) {
			defer reduceWG.Done()
			reduced[r] = reduce(r, mapOutputs)
			fmt.Printf("reducer %d finished with %d distinct words\n", r, len(reduced[r]))
		}(r)
	}
	reduceWG.Wait()

	type entry struct {
		word  string
		count int
	}
	var all []entry
	for _, m := range reduced {
		for w, c := range m {
			all = append(all, entry{w, c})
		}
	}
	sort.Slice(all, func(a, b int) bool {
		if all[a].count != all[b].count {
			return all[a].count > all[b].count
		}
		return all[a].word < all[b].word
	})
	for _, e := range all {
		fmt.Printf("%-8s %d\n", e.word, e.count)
	}
}
