package main

import (
	"bufio"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"github.com/anacrolix/torrent"
	"github.com/anacrolix/torrent/metainfo"
	"github.com/cheggaaa/pb/v3"

	"github.com/sqweek/dialog"
)

const infoHash = "f59269930d5d91dc4d65782d71399082cc355ce4"

func main() {
	log.SetOutput(os.Stdout)

	code := run()

	waitForEnter()
	os.Exit(code)
}

func run() int {
	log.Println("Select a directory")

	dir, err := dialog.Directory().Title("Select a directory").Browse()

	if errors.Is(err, dialog.ErrCancelled) {
		log.Println("No directory selected.")

		return 0
	}

	if err != nil {
		log.Printf("Failed to pick directory: %v", err)

		return 1
	}

	log.Printf("Selected directory: %s", dir)

	log.Println("Creating torrent client...")

	clientConfig := torrent.NewDefaultClientConfig()
	clientConfig.DataDir = dir
	clientConfig.Seed = false
	client, err := torrent.NewClient(clientConfig)

	if err != nil {
		log.Printf("Failed to create torrent client: %v", err)

		return 1
	}

	defer client.Close()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(quit)

	log.Println("Ctrl-C to cancel")

	log.Println("Initializing torrent...")

	t, _ := client.AddTorrentInfoHash(metainfo.NewHashFromHex(infoHash))

	log.Println("Getting info...")

	select {
	case <-t.GotInfo():
	case <-quit:
		log.Println("Download interrupted.")

		return 1
	}

	log.Printf("Downloading %s...", t.Name())

	t.DownloadAll()

	progressBar := pb.Full.Start64(t.Info().TotalLength())
	progressBar.Set(pb.Bytes, true)
	progressBar.SetRefreshRate(time.Second)

	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			progressBar.SetCurrent(t.BytesCompleted())
		case <-t.Complete().On():
			progressBar.SetCurrent(t.BytesCompleted())
			progressBar.Finish()
			log.Println("Download completed.")

			return 0
		case <-quit:
			progressBar.Finish()
			log.Println("Download interrupted.")

			return 1
		}
	}
}

// When started by double-clicking, Windows closes the console window as soon as the program exits.
// Keep it open so the user can read the final message.
func waitForEnter() {
	if runtime.GOOS != "windows" {
		return
	}

	fmt.Print("Press Enter to exit...")
	_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
}
