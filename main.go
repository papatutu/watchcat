package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	probing "github.com/prometheus-community/pro-bing"
)

func main() {
	var (
		endpoint    string
		interval    time.Duration
		command     string
		timeout     time.Duration
		maxFailures int
	)

	flag.StringVar(&endpoint, "url", "", "Endpoint to check (e.g., http://example.com or tcp://1.2.3.4:80)")
	flag.DurationVar(&interval, "interval", 10*time.Second, "Check interval")
	flag.StringVar(&command, "exec", "", "Command to execute on failure")
	flag.DurationVar(&timeout, "timeout", 5*time.Second, "Connection timeout")
	flag.IntVar(&maxFailures, "fails", 3, "Number of consecutive failures before executing command")
	flag.Parse()

	if endpoint == "" || command == "" {
		flag.Usage()
		os.Exit(1)
	}

	log.Printf("Starting monitor for %s every %v. Command on error: %s", endpoint, interval, command)

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	failures := 0

	for range ticker.C {
		if err := checkConnection(endpoint, timeout); err != nil {
			failures++
			log.Printf("Check failed (%d/%d): %v", failures, maxFailures, err)

			if failures >= maxFailures {
				log.Printf("Max failures reached. Executing command...")
				if err := runCommand(command); err != nil {
					log.Printf("Error executing command: %v", err)
				} else {
					log.Printf("Command executed successfully.")
				}
				// Reset failures after execution? Or keep failing?
				// Usually, you might want to back off or reset. Let's reset for now to avoid spamming if the command fixes it.
				failures = 0
			}
		} else {
			if failures > 0 {
				log.Printf("Connection recovered.")
			}
			failures = 0
		}
	}
}

func checkConnection(endpoint string, timeout time.Duration) error {
	if strings.HasPrefix(endpoint, "http://") || strings.HasPrefix(endpoint, "https://") {
		client := &http.Client{
			Timeout: timeout,
		}
		resp, err := client.Get(endpoint)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		if resp.StatusCode < 200 || resp.StatusCode >= 400 {
			return fmt.Errorf("received status code %d", resp.StatusCode)
		}
		return nil
	} else if strings.HasPrefix(endpoint, "tcp://") {
		conn, err := net.DialTimeout("tcp", strings.TrimPrefix(endpoint, "tcp://"), timeout)
		if err != nil {
			return err
		}
		conn.Close()
		return nil
	} else if strings.HasPrefix(endpoint, "icmp://") {
		host := strings.TrimPrefix(endpoint, "icmp://")
		pinger, err := probing.NewPinger(host)
		if err != nil {
			return err
		}
		pinger.Count = 1
		pinger.Timeout = timeout

		// Windows requires privileged mode for ICMP
		if runtime.GOOS == "windows" {
			pinger.SetPrivileged(true)
		}

		err = pinger.Run() // Blocks until finished.
		if err != nil {
			return err
		}
		if pinger.Statistics().PacketsRecv == 0 {
			return fmt.Errorf("icmp ping failed: 0 packets received")
		}
		return nil
	}

	return fmt.Errorf("unsupported protocol in endpoint: %s", endpoint)
}

func runCommand(cmdStr string) error {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/C", cmdStr)
	} else {
		// Use sh -c to allow command chaining and shell features
		cmd = exec.Command("sh", "-c", cmdStr)
	}
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
