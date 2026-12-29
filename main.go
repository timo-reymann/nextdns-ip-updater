package main

import (
	"errors"
	"flag"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const defaultInterval = 15 * time.Minute

func main() {
	runOnce := flag.Bool("once", false, "run a single update for every config id and exit")
	flag.Parse()
	if os.Getenv("NEXTDNS_ONCE") == "true" {
		*runOnce = true
	}

	nextdnsId := os.Getenv("NEXTDNS_ACCOUNT_ID")
	if nextdnsId == "" {
		println("ERR: NEXTDNS_ACCOUNT_ID is missing")
		os.Exit(2)
	}

	var configIds []string
	for _, configId := range strings.Split(os.Getenv("NEXTDNS_CONFIG_ID"), ",") {
		if trimmed := strings.TrimSpace(configId); trimmed != "" {
			configIds = append(configIds, trimmed)
		}
	}
	if len(configIds) == 0 {
		println("ERR: NEXTDNS_CONFIG_ID should at least contain one id")
		os.Exit(2)
	}

	if *runOnce {
		os.Exit(runUpdate(configIds, nextdnsId))
	}

	for {
		runUpdate(configIds, nextdnsId)
		time.Sleep(defaultInterval)
	}
}

// runUpdate updates all config ids and returns 1 if any of them failed,
// so schedulers can act on a non-zero exit code.
func runUpdate(configIds []string, nextdnsId string) int {
	failed := false
	for _, configId := range configIds {
		if err := updateForConfig(configId, nextdnsId); err != nil {
			failed = true
		}
	}
	if failed {
		return 1
	}
	return 0
}

func updateForConfig(configId, nextdnsId string) error {
	print("Updating " + configId + " ... ")
	url := "https://link-ip.nextdns.io/" + configId + "/" + nextdnsId
	res, err := http.Get(url)

	if err != nil {
		println(" => ERR: " + err.Error())
		return err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		println(" => ERR: " + err.Error())
		return err
	}

	if res.StatusCode < 200 || res.StatusCode > 299 {
		println(" => ERR: unexpected status " + res.Status + ": " + string(body))
		return errors.New("unexpected status " + res.Status)
	}

	println(" => " + string(body))
	return nil
}
