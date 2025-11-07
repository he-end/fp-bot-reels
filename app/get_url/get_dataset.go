package geturl

import (
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"log"
	"mybot-reels/app"
	"net/http"
	"os"
	"time"
)

// type DatasetRespModels struct{
//
// }

type SliceDatasetModels struct {
	VideoUrl       string  `json:"videoUrl"`
	Caption        string  `json:"caption"`
	VideoDuaration float64 `json:"videoDuration"`
}

type DataSetModels []SliceDatasetModels

func WriteJSON(data DataSetModels, id string) {
	fmt.Println("====== write file urls.json json =======")
	dataSet, _ := json.Marshal(data)
	workDir, _ := os.Getwd()
	writeFileErr := ioutil.WriteFile(workDir+"/data/"+id+"/json/urls.json", dataSet, 0644)
	if writeFileErr != nil {
		log.Fatal(writeFileErr)
	}
	log.Println("done...")
}
func FilterDurationVideoAndSave(data DataSetModels, id string) {
	validVideo := DataSetModels{}
	for _, list := range data {
		if list.VideoDuaration < 90 {
			validVideo = append(validVideo, list)
		}
	}
	WriteJSON(validVideo, id)
}
func GetDatasetFromAPIFY(id string) {
	fmt.Println("=========== Get Dataset ===========")
	datasetID := NewDatasetToAPIFY(id)
	time.Sleep(time.Duration(60) * time.Second)
	// datasetID := "XCsIpcQlQRuBGV3KZ"
	urls := fmt.Sprintf("%s/datasets/%s/items",
		app.Utils.BaseURLAPIFY, //base urls
		datasetID,              // dataset ID
	)
	req, _ := http.NewRequest("GET", urls, nil)
	client := &http.Client{}
	resp, _ := client.Do(req)
	readResp, _ := io.ReadAll(resp.Body)
	// fmt.Println(string(readResp))
	datasetModel := DataSetModels{}
	decodeErr := json.Unmarshal(readResp, &datasetModel)
	if decodeErr != nil {
		log.Fatal(decodeErr)
	}
	FilterDurationVideoAndSave(datasetModel, id)
	fmt.Println("Done..")
	// return

}
