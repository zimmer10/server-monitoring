package main

import (
	"encoding/json"
	"log"
	"os"
	"time"
	"context"
	"os/signal"

	"github.com/zimmer10/server-monitoring/internal/collector"
)

func main() {
	cfg, err := collector.LoadConfig("config.json")
	if err != nil {
		log.Fatal(err)
	}

	f, err := os.OpenFile(cfg.OutputFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	
	if err != nil {
		log.Fatal(err)
	}
    defer f.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	for {
		select {
		case <- ctx.Done():
			return
		default:
			metric, err := collector.Collect(ctx, cfg.Host)
			if err != nil {
				log.Printf("ошибка сбора метрик: %v", err)
				continue
			}

			data, err := json.Marshal(metric)
			if err != nil {
				log.Fatal(err)
			}

			data = append(data, '\n')
			_, err = f.Write(data)
			if err != nil {
				log.Printf("ошибка записи: %v", err)
			}
			

			time.Sleep(time.Duration(cfg.IntervalSeconds) * time.Second)
		}
	}
}