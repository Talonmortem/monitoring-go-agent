package main

import (
	"fmt"
	"time"

	"github.com/Talonmortem/monitoring-go-agent/collector"
	"github.com/Talonmortem/monitoring-go-agent/config"
)

func main() {
	cfg, err := config.GetConfig("config.json")
	if err != nil {
		panic(err)
	}

	for {
		stats, err := collector.CollectStats(cfg)
		if err != nil {
			fmt.Println("Collect error:", err)
		}

		err = collector.SendStats(cfg, stats)
		if err != nil {
			fmt.Println("Send error:", err)
		} else {
			fmt.Println("Sent successfully")
		}

		time.Sleep(time.Second * time.Duration(cfg.Interval))
	}

}
