package main

import (
	"fmt"
	"os"
	"os/exec"
)

func main() {
	url := os.Getenv("YOUTUBE_URL")
	if len(os.Args) > 1 {
		url = os.Args[1]
	}
	if url == "" {
		url = "https://www.youtube.com/watch?v=1BcYN4tRqOQ"
	}

	outputDir := "/downloads"
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create output dir: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Downloading: %s\n", url)

	cmd := exec.Command("yt-dlp",
		// Best video + best audio, merged into mp4
		"-f", "bestvideo+bestaudio/best",
		"--merge-output-format", "mp4",
		// Output path
		"-o", outputDir+"/%(title)s.%(ext)s",
		// Show progress
		"--progress",
		// Embed metadata
		"--embed-metadata",
		url,
	)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Download failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("\nDone! File saved to %s/\n", outputDir)
}
