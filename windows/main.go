//go:build windows

package main

import (
	"crypto/sha256"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const pollInterval = 250 * time.Millisecond

func main() {
	installFlag := flag.Bool("install", false, "register for autostart at user logon and exit")
	uninstallFlag := flag.Bool("uninstall", false, "unregister from autostart and exit")
	flag.Parse()

	switch {
	case *installFlag:
		exe, err := install()
		if err != nil {
			notify("install failed: " + err.Error())
			os.Exit(1)
		}
		// Spawn a detached daemon. The mutex guard in the new process
		// turns this into a no-op when an instance is already running.
		spawn := exec.Command(exe)
		startMsg := "Will start at next login."
		if err := spawn.Start(); err == nil {
			spawn.Process.Release()
			startMsg = "Daemon started; will also start at next login."
		}
		notify(fmt.Sprintf("Installed:\n%s\n\n%s", exe, startMsg))
		return
	case *uninstallFlag:
		if err := uninstall(); err != nil {
			notify("uninstall failed: " + err.Error())
			os.Exit(1)
		}
		notify("Uninstalled. Stopping daemon.")
		// taskkill matches by image name, so it also terminates this
		// process. The MessageBox above has already returned.
		exec.Command("taskkill", "/F", "/IM", "ssh-clipboard.exe").Run()
		return
	}

	if !ensureSingleton() {
		os.Exit(0)
	}

	log.SetFlags(log.LstdFlags)

	home, err := os.UserHomeDir()
	if err != nil {
		log.Fatalf("home dir: %v", err)
	}
	dir := filepath.Join(home, ".clipboard")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		log.Fatalf("create %s: %v", dir, err)
	}

	// The GUI-subsystem build has no console; redirect log output to a file
	// so failures stay diagnosable.
	logPath := filepath.Join(dir, "ssh-clipboard.log")
	if f, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
		log.SetOutput(f)
	}

	inPath := filepath.Join(dir, "in.txt")
	outPath := filepath.Join(dir, "out.txt")

	log.Printf("watching %s", dir)

	var lastInMod time.Time
	// lastSetHash records what the clipboard "should" be after our last
	// touch — either the value we pushed from in.txt or the value we
	// observed and copied to out.txt. A clipboard value whose hash matches
	// lastSetHash is not propagated to out.txt.
	var lastSetHash [32]byte

	for {
		if info, err := os.Stat(inPath); err == nil && info.ModTime().After(lastInMod) {
			lastInMod = info.ModTime()
			content, err := os.ReadFile(inPath)
			if err != nil {
				log.Printf("read %s: %v", inPath, err)
			} else if err := setClipboardText(string(content)); err != nil {
				log.Printf("set clipboard: %v", err)
			} else {
				lastSetHash = sha256.Sum256(content)
			}
		}

		text, ok, err := getClipboardText()
		if err != nil {
			log.Printf("get clipboard: %v", err)
		} else if ok {
			normalized := []byte(strings.ReplaceAll(text, "\r\n", "\n"))
			normalized = []byte(strings.ReplaceAll(string(normalized), "\r", "\n"))
			h := sha256.Sum256(normalized)
			if h != lastSetHash {
				if err := writeIfChanged(outPath, normalized); err != nil {
					log.Printf("write %s: %v", outPath, err)
				} else {
					lastSetHash = h
				}
			}
		}

		time.Sleep(pollInterval)
	}
}

// writeIfChanged skips the write when the file already holds data, so
// scp polling on the macOS side cannot see a fake update.
func writeIfChanged(path string, data []byte) error {
	if existing, err := os.ReadFile(path); err == nil {
		if sha256.Sum256(existing) == sha256.Sum256(data) {
			return nil
		}
	}
	return os.WriteFile(path, data, 0o644)
}
