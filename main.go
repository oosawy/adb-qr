package main

import (
	"context"
	"flag"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/grandcat/zeroconf"
	"github.com/mdp/qrterminal/v3"
)

func main() {
	noConnect := flag.Bool("no-connect", false, "skip automatic adb connect after pairing")
	timeout := flag.Int("timeout", 120, "mDNS browse timeout in seconds")
	flag.Parse()

	if _, err := exec.LookPath("adb"); err != nil {
		fmt.Fprintln(os.Stderr, "error: adb not found in PATH. Install Android SDK Platform-Tools and add it to your PATH.")
		os.Exit(1)
	}

	serviceName := generateServiceName()
	password := generatePassword()
	qrContent := fmt.Sprintf("WIFI:T:ADB;S:%s;P:%s;;", serviceName, password)

	fmt.Println("Scan the QR code to pair your device:")
	fmt.Println()
	qrterminal.GenerateHalfBlock(qrContent, qrterminal.L, os.Stdout)
	fmt.Println()
	fmt.Println("On your Android device, go to:")
	fmt.Println("  Settings > Developer options > Wireless debugging > Pair device with QR code")
	fmt.Println()

	fmt.Printf("Waiting for service '%s' via mDNS (timeout: %ds)...\n", serviceName, *timeout)

	entry, err := browseForPairing(serviceName, *timeout)
	if err != nil {
		fmt.Fprintf(os.Stderr, "\nFailed to discover device: %v\n", err)
		fmt.Fprintln(os.Stderr, "Please run adb-qr again and retry.")
		os.Exit(1)
	}

	ip := entry.AddrIPv4[0].String()
	addr := fmt.Sprintf("%s:%d", ip, entry.Port)
	fmt.Printf("\nDevice found: %s\n", addr)
	fmt.Printf("Pairing: adb pair %s\n", addr)

	if err := runAdbPair(addr, password); err != nil {
		fmt.Fprintf(os.Stderr, "Pairing failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Pairing successful!")

	if *noConnect {
		return
	}

	fmt.Printf("\nWatching for _adb-tls-connect._tcp.local. (timeout: %ds)...\n", *timeout)

	connectEntry, err := browseForConnect(ip, *timeout)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Connect entry not found: %v\n", err)
		fmt.Fprintln(os.Stderr, "Run adb connect manually.")
		os.Exit(1)
	}

	connectAddr := fmt.Sprintf("%s:%d", ip, connectEntry.Port)
	fmt.Printf("Connecting: adb connect %s\n", connectAddr)

	out, err := exec.Command("adb", "connect", connectAddr).CombinedOutput()
	fmt.Print(string(out))
	if err != nil {
		fmt.Fprintf(os.Stderr, "adb connect failed: %v\n", err)
		os.Exit(1)
	}
}

func browseForPairing(serviceName string, timeoutSec int) (*zeroconf.ServiceEntry, error) {
	resolver, err := zeroconf.NewResolver(nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create resolver: %w", err)
	}

	entries := make(chan *zeroconf.ServiceEntry)
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeoutSec)*time.Second)
	defer cancel()

	if err := resolver.Browse(ctx, "_adb-tls-pairing._tcp", "local.", entries); err != nil {
		return nil, fmt.Errorf("mDNS browse failed: %w", err)
	}

	for {
		select {
		case entry, ok := <-entries:
			if !ok {
				return nil, fmt.Errorf("mDNS channel closed unexpectedly")
			}
			if entry.Instance == serviceName && len(entry.AddrIPv4) > 0 {
				return entry, nil
			}
		case <-ctx.Done():
			return nil, fmt.Errorf("timed out after %ds", timeoutSec)
		}
	}
}

func browseForConnect(targetIP string, timeoutSec int) (*zeroconf.ServiceEntry, error) {
	resolver, err := zeroconf.NewResolver(nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create resolver: %w", err)
	}

	entries := make(chan *zeroconf.ServiceEntry)
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeoutSec)*time.Second)
	defer cancel()

	if err := resolver.Browse(ctx, "_adb-tls-connect._tcp", "local.", entries); err != nil {
		return nil, fmt.Errorf("mDNS browse failed: %w", err)
	}

	for {
		select {
		case entry, ok := <-entries:
			if !ok {
				return nil, fmt.Errorf("mDNS channel closed unexpectedly")
			}
			for _, addr := range entry.AddrIPv4 {
				if addr.String() == targetIP {
					return entry, nil
				}
			}
		case <-ctx.Done():
			return nil, fmt.Errorf("timed out after %ds", timeoutSec)
		}
	}
}

func runAdbPair(addr, password string) error {
	out, err := exec.Command("adb", "pair", addr, password).CombinedOutput()
	output := string(out)
	fmt.Print(output)
	if err != nil {
		return fmt.Errorf("adb pair exited with error: %w", err)
	}
	if strings.Contains(output, "Failed") {
		return fmt.Errorf("adb pair reported failure")
	}
	return nil
}

func generateServiceName() string {
	const chars = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, 8)
	for i := range b {
		b[i] = chars[rand.Intn(len(chars))]
	}
	return "studio-" + string(b)
}

func generatePassword() string {
	const digits = "0123456789"
	b := make([]byte, 10)
	for i := range b {
		b[i] = digits[rand.Intn(len(digits))]
	}
	return string(b)
}
