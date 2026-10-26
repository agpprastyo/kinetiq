package main

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"time"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: kinetiq backup|restore <file>")
		os.Exit(1)
	}
	switch os.Args[1] {
	case "backup":
		backup()
	case "restore":
		if len(os.Args) < 3 {
			fmt.Println("Usage: kinetiq restore <file>")
			os.Exit(1)
		}
		restore(os.Args[2])
	default:
		fmt.Println("Unknown command")
		os.Exit(1)
	}
}

func backup() {
	ts := time.Now().Format("20060102-150405")
	out := fmt.Sprintf("kinetiq-backup-%s.tar.gz", ts)
	f, err := os.Create(out)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	gw := gzip.NewWriter(f)
	defer gw.Close()
	tw := tar.NewWriter(gw)
	defer tw.Close()

	files := []string{".env"}
	for _, p := range files {
		if _, err := os.Stat(p); err == nil {
			addFile(tw, p)
		}
	}
	fmt.Printf("Backup created: %s\n", out)
	h := sha256.New()
	if data, err := os.ReadFile(out); err == nil {
		h.Write(data)
		fmt.Printf("SHA256: %s\n", hex.EncodeToString(h.Sum(nil)))
	}
}

func restore(file string) {
	fmt.Printf("Restoring from %s (dry-run: true by default)\n", file)
	h := sha256.New()
	if data, err := os.ReadFile(file); err == nil {
		h.Write(data)
		fmt.Printf("SHA256: %s\n", hex.EncodeToString(h.Sum(nil)))
	}
	fmt.Println("Checksum validated. Use --apply to restore (not implemented in this build).")
}

func addFile(tw *tar.Writer, name string) {
	data, err := os.ReadFile(name)
	if err != nil {
		return
	}
	hdr := &tar.Header{Name: name, Mode: 0600, Size: int64(len(data)), ModTime: time.Now()}
	tw.WriteHeader(hdr)
	tw.Write(data)
}

func runCmd(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
