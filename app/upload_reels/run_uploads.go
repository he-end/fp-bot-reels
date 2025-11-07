package uploadreels

import (
	"fmt"
	"log"
	"math/rand"
	"mybot-reels/app"
	geturl "mybot-reels/app/get_url"
	download "mybot-reels/app/get_video"
	createsession "mybot-reels/app/upload_reels/create_session"
	gettoken "mybot-reels/app/upload_reels/get_token"
	"mybot-reels/app/upload_reels/publish"
	uploadphase "mybot-reels/app/upload_reels/upload_phase"
	"time"
)

func RunUploadsReels() {
	pages := app.ReadPagesJSON()
	pg := []string{}
	for _, v := range pages {
		pg = append(pg, v.ID)
	}

	log.Println("==== [ run upload ] ===")
	// Get List Of Token
	log.Println("---> get token")
	runGetToken := gettoken.GetAccessTokenModels{
		EndPoint:    fmt.Sprintf("%v/%v/accounts", app.Utils.BaseUrlGraphApi, app.Utils.UserID),
		AccessToken: app.Utils.SystemUserAccess,
	}
	//checking error of list token
	listOfToken, err := runGetToken.GetAccessToken()
	if err != nil {
		// fmt.Println("error")
		log.Fatal("error get token : ", err)
	}

	{
		// check any token or not
		if len(listOfToken.Data) == 0 {
			// fmt.Println("cant get any token, please check your USER SYSTEM TOKEN.")
			fmt.Printf("please check your assets or pages of user. if you sure he have the page, please check the TOKEN in '.env' file, where if it isnt correct, the program cant run.\n ifyou are not sure TOKEN is correct, you can remove '.env' file, and run $./setup again.\n\n")
			log.Fatal("\n🔴 error get token or token is empty")
		}
	}

	for _, list := range listOfToken.Data {
		id := list.ID
		if !app.Contains(pg, id) {
			continue
		}

		log.Println("---> create session")
		// create a session from each page
		runCreateSession := createsession.CreateSessionModels{
			EndPoint: fmt.Sprintf("%v/%v/video_reels",
				app.Utils.BaseUrlGraphApi, // Base URL
				list.ID,                   // page id
			),
			PageAccessToken: list.AccessToken, // page access token
			UploadPhase:     "start",          // upload phase
			Header: createsession.Header{ // header
				ContentType: "application/json",
			},
		}
		getSession, getSessionErr := runCreateSession.CreateSession()
		if getSessionErr != nil {
			log.Fatal("get session error")
		}

		// Upload Video
		log.Println("---> upload video")
		log.Println("==== [ get content ] ===")
		// get video, edit, and details of post
		// (x) is define how many content in database for posted
		// if x false, it's equal content is have an empty and system will donwloading content
		filePath, caption, x := download.GetContent(id)
		if !x {
			done := make(chan bool)
			fmt.Println("==== downloading content ====")
			go func(idPage string) {
				geturl.GetDatasetFromAPIFY(idPage)
				done <- true
			}(id)
			<-done
			fmt.Println("==== download waiting upload ====")
			defer download.DownloadAllVideos(id)
		}
		runUpload := uploadphase.UploadPhaseModels{
			Rupload:     getSession,       // session of post, that get in line 66, variable getSession
			AccessToken: list.AccessToken, // Page Token
		}
		fmt.Println("==============", filePath)
		uploader, _ := runUpload.UploadPhase(filePath) // upload process
		if !uploader.Success {
			log.Fatal("upload error")
		}

		log.Println("---> publish")
		// published
		publishParams := publish.PublishModelsParams{
			EndPoint:    fmt.Sprintf("%v/%v/video_reels", app.Utils.BaseUrlGraphApi, list.ID), // endpoint for publish post
			AccessToken: list.AccessToken,                                                     // page token
			VideoID:     getSession.VideoID,                                                   // this video id where we get in getSession in first step of create post, check in line 66 variable getSession
			UploadPhase: "finish",                                                             // finish is value of Upload Phase
			VideoState:  "PUBLISHED",                                                          // that is PUBLISHED or SCHEDULES
			Description: caption,                                                              // caption, we can get in data/json/content.json. check in line 77, variable caption.
		}
		publishParams.Publish(id) // runnng publish
		// defer os.Remove()
		// sleep
		timeSleep := rand.Intn(20)
		log.Println(timeSleep, " second")
		time.Sleep(time.Second * time.Duration(timeSleep))
	}
}
