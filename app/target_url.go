package app

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
)

type TargetContent struct {
	TargetContent string `json:"target_content"`
}

func CheckUrl(url string) bool {
	if url == "" {
		return false
	}
	req, _ := http.NewRequest("GET", url, nil)
	client := http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return false
	}
	code := resp.StatusCode
	return code == 200
}

func (data TargetContent) Save(id string) {
	path := fmt.Sprintf("data/%v/json/target_content.json", id)
	encode, _ := json.Marshal(data)
	saveErr := ioutil.WriteFile(path, encode, 0644)
	if saveErr != nil {
		log.Fatal("save error : ", saveErr)
	}
}

func InputTargetUrl(id string) (TargetUrl TargetContent) {
	var url string
	for {

		fmt.Print("🟡 input target url for content  ")
		fmt.Print(id, " :")
		_, err := fmt.Scanln(&url)
		if err != nil {
			fmt.Println("🔴 input is not valid")
			var garbage string
			fmt.Scanln(&garbage)
			continue
		}
		fmt.Println("🟡checking url...")
		if !CheckUrl(url) {
			fmt.Println("🔴 url is not valid")
			continue
		}
		TargetUrl = TargetContent{
			TargetContent: url,
		}
		break
	}
	return
}
