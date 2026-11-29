package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type task struct {
	ID      int
	Payload string
	Status  string
	Result  string
}

var (
	name  = flag.String("name", "worker-1", "this worker's name")
	stage = flag.String("stage", "split", "split or upper")
	in    = flag.String("in", "http://localhost:8081", "queue this worker pulls from")
	out   = flag.String("out", "http://localhost:8082", "queue this worker submits to (split stage only)")
)

func complete(client *http.Client, id int, result string) error {
	params := url.Values{}
	params.Set("id", strconv.Itoa(id))
	params.Set("result", result)
	resp, err := client.Post(*in+"/complete?"+params.Encode(), "", nil)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

func submit(client *http.Client, payload string) error {
	params := url.Values{}
	params.Set("payload", payload)
	resp, err := client.Post(*out+"/submit?"+params.Encode(), "", nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("submit returned %d", resp.StatusCode)
	}
	return nil
}

func handle(client *http.Client, t task) (string, error) {
	if *stage == "split" {
		words := strings.Fields(t.Payload)
		for _, w := range words {
			if err := submit(client, w); err != nil {
				return "", err
			}
		}
		return fmt.Sprintf("%d words", len(words)), nil
	}
	time.Sleep(time.Second)
	return strings.ToUpper(t.Payload), nil
}

func main() {
	flag.Parse()
	client := &http.Client{Timeout: 5 * time.Second}

	for {
		resp, err := client.Get(*in + "/pull")
		if err != nil {
			fmt.Printf("[%s] could not reach queue: %v\n", *name, err)
			time.Sleep(time.Second)
			continue
		}
		if resp.StatusCode == http.StatusNoContent {
			resp.Body.Close()
			time.Sleep(time.Second)
			continue
		}

		var t task
		err = json.NewDecoder(resp.Body).Decode(&t)
		resp.Body.Close()
		if err != nil {
			fmt.Printf("[%s] could not decode task: %v\n", *name, err)
			time.Sleep(time.Second)
			continue
		}

		fmt.Printf("[%s] (%s) picked up task %d: %s\n", *name, *stage, t.ID, t.Payload)
		result, err := handle(client, t)
		if err != nil {
			fmt.Printf("[%s] task %d failed: %v\n", *name, t.ID, err)
			continue
		}
		if err := complete(client, t.ID, result); err != nil {
			fmt.Printf("[%s] could not report task %d: %v\n", *name, t.ID, err)
			continue
		}
		fmt.Printf("[%s] finished task %d: %s\n", *name, t.ID, result)
	}
}
