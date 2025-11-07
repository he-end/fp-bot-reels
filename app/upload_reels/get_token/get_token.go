package gettoken

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
)

type GetAccessTokenModels struct {
	EndPoint    string
	AccessToken string
}

type DataModels struct {
	AccessToken string `json:"access_token"`
	Name        string `json:"name"`
	ID          string `json:"ID"`
}
type ResGetAccessTokenModels struct {
	Data []DataModels `json:"data, required"`
}

func (models GetAccessTokenModels) GetAccessToken() (ResGetAccessTokenModels, error) {
	urls := fmt.Sprintf("%v?access_token=%s",
		models.EndPoint,    //Base URL
		models.AccessToken, //access_token 'USER ACCOUNT TOKEN'
	)
	req, reqErr := http.NewRequest("GET", urls, nil)
	if reqErr != nil {
		log.Println("please check connect internet")
	}
	client := http.Client{}
	resp, respErr := client.Do(req)
	if respErr != nil {
		log.Printf("please check connection internet.\n")
		log.Fatal("error get token : ", respErr)
	}
	defer resp.Body.Close()
	resModel := ResGetAccessTokenModels{}
	// readRes, _ := io.ReadAll(resp.Body)
	// fmt.Println(string(readRes))
	decodeErr := json.NewDecoder(resp.Body).Decode(&resModel)
	// decode.DisallowUnknownFields()
	// decodeErr := decode.Decode(&resModel)
	// decodeErr := json.Unmarshal(readRes, &resModel)
	if decodeErr != nil {
		fmt.Printf("🔴 please check connection. if you sure it is not because of that. please check USER SYSTEM TOKEN in '.env' file.\n\n")
		// log.Println("error get token : ", decodeErr)
		return resModel, decodeErr
	} else if len(resModel.Data) == 0 {
		fmt.Println(resModel.Data)
		return resModel, errors.New("🔴 cant get any token, please check connection. if you sure it is not because of that. please check USER SYSTEM TOKEN in '.env' file")
	}
	return resModel, nil
}
