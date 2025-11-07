package geturl

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mybot-reels/app"
	"net/http"
	"os"
)

type DataModels struct {
	DefaultDatasetId string `json:"defaultDatasetId"`
}

type ResModels struct {
	Data DataModels `json:"data"`
}

type TargetContent app.TargetContent

func GettargetContent(id string) (url_target string) {
	workDir, _ := os.Getwd()
	filepath := fmt.Sprintf("%v/data/%v/json/target_content.json", workDir, id)
	file, err := os.Open(filepath)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	var targetContent TargetContent
	decodeErr := json.NewDecoder(file).Decode(&targetContent)
	if decodeErr != nil {
		log.Fatal(decodeErr)
		return
	}
	return targetContent.TargetContent
}

func NewDatasetToAPIFY(id string) (dataset_id string) {
	targetContent := GettargetContent(id)
	payload := fmt.Sprintf(`{"addParentData": false,
		"directUrls": [
			"%v"
		],
		"enhanceUserSearchWithFacebookPage": false,
		"isUserReelFeedURL": false,
		"isUserTaggedFeedURL": false,
		"onlyPostsNewerThan": "2 week",
		"resultsLimit": 20,
		"resultsType": "stories",
		"searchLimit": 1,
		"searchType": "hashtag"
	}`, targetContent)

	var Body = []byte(payload)

	utils := app.Utils
	body := Body
	urls := fmt.Sprintf("%s?token=%s", utils.URLNewDatasetAPIFY, utils.TokenAPIFY)
	req, _ := http.NewRequest("POST", urls, bytes.NewBuffer(body))
	// fmt.Println(bytes.NewBuffer(body))
	var respModels ResModels

	req.Header.Set("Content-Type", "application/json")
	client := http.Client{}
	resp, _ := client.Do(req)

	readRespone, _ := io.ReadAll(resp.Body)
	unmarshalErr := json.Unmarshal(readRespone, &respModels)
	if unmarshalErr != nil {
		log.Fatal("error")
	}
	resp.Body.Close()
	// fmt.Println(respModels.Data.DefaultDatasetId)
	return respModels.Data.DefaultDatasetId
}
