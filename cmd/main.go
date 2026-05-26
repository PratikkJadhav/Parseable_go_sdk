package main

import (
	"context"
	"fmt"
	"time"

	parseable "github.com/PratikkJadhav/parseable-go"
)

func main() {
	client := parseable.NewClient(parseable.Config{
		URL:      "http://localhost:8000",
		Username: "admin",
		Password: "admin",
	})

	ctx := context.Background()

	err := client.CreateStream(ctx, "teststream")
	if err != nil {
		fmt.Println("CreateStream error:", err)
		return
	}
	fmt.Println("Stream created")

	err = client.InsertLogs(ctx, "teststream", []map[string]any{
		{"message": "hello from SDK", "level": "info"},
		{"message": "payment failed", "level": "error"},
	})
	if err != nil {
		fmt.Println("InsertLogs error:", err)
		return
	}
	fmt.Println("Logs inserted")

	batcher := parseable.NewBatcher(client, "teststream", 5, 3*time.Second)

	batcher.Add(map[string]any{"message": "batched log 1", "level": "info"})
	batcher.Add(map[string]any{"message": "batched log 2", "level": "info"})
	batcher.Add(map[string]any{"message": "batched log 3", "level": "info"})

	fmt.Println("Waiting for batcher to flush...")
	time.Sleep(5 * time.Second) // wait for auto flush
	batcher.Stop()
	fmt.Println("Batcher stopped")

	results, err := client.QueryLogs(
		ctx,
		"select * from teststream",
		time.Now().Add(-1*time.Hour),
		time.Now(),
	)
	if err != nil {
		fmt.Println("QueryLogs error:", err)
		return
	}
	fmt.Printf("Got %d logs back\n", len(results))
	for _, log := range results {
		fmt.Println(log)
	}
}
