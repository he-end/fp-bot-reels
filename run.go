package main

import (
	"log"
	"mybot-reels/app"
	uploadreels "mybot-reels/app/upload_reels"
	"time"

	"github.com/go-co-op/gocron"
)

var mode string

func main() {
	switch mode {
	case "setup":
		CreateEnv()
		CheckAllPath()
	case "options":
		Options()
	case "run":
		app.GetEnv()
		log.Println("standby")
		// uploadreels.RunUploadsReels()
		timeLoc, _ := time.LoadLocation("Asia/Jakarta")
		schedules := gocron.NewScheduler(timeLoc)
		schedules.Every(1).Day().At("09:00").Do(uploadreels.RunUploadsReels)
		schedules.Every(1).Day().At("17:30").Do(uploadreels.RunUploadsReels)
		schedules.StartBlocking()
	}

	// testing
	// workDir, _ := os.Getwd()
	// editvideo.EditVideo("data/545596231979348/videos/video_upload2.mp4", "data/545596231979348/videos/test.mp4", "545596231979348")
	// download.GetContent()
	// geturl.GetDatasetFromAPIFY()
	// download.DownloadContent("549594571571656")
	// download.DownloadAllVideos("549594571571656")
}
