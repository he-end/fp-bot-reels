package app

import (
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Utilization struct {
	BaseURLAPIFY       string
	URLNewDatasetAPIFY string
	TokenAPIFY         string
	BaseUrlGraphApi    string
	UserID             string
	SecretAPP          string
	// AppID              string
	SystemUserAccess string
}

var Utils *Utilization

func GetEnv() {
	Utils = new(Utilization)
	// workDir, _ := os.Getwd()
	for {
		loadEnv := godotenv.Load(".env")
		if loadEnv != nil {
			log.Println("🟡 load env")
			time.Sleep(time.Duration(2) * time.Second)
			continue
		}
		break
	}

	loadEnv := godotenv.Load(".env")
	if loadEnv == nil {
		//APIFY
		Utils.BaseURLAPIFY = os.Getenv("BASE_URL_APIFY")
		Utils.URLNewDatasetAPIFY = os.Getenv("URL_NEW_DATASET_APIFY")
		Utils.TokenAPIFY = os.Getenv("TOKEN_APIFY")
		Utils.BaseUrlGraphApi = os.Getenv("BASE_URL_GRAPH_API")
		Utils.UserID = os.Getenv("USER_ID")
		Utils.SecretAPP = os.Getenv("SECRET_APP")
		// Utils.AppID = os.Getenv("APP_ID")
		Utils.SystemUserAccess = os.Getenv("SYSTEM_USER_ACCESS")

		// return Utilization{
		// 	BaseURLAPIFY:       BaseUrlApify,
		// 	URLNewDatasetAPIFY: URLNewDatasetApify,
		// 	TokenAPIFY:         TokenApify,
		// 	BaseUrlGraphApi:    BaseUrlGraphApi,
		// 	UserID:             UserId,
		// 	SecretAPP:          SecretApp,
		// 	AppID:              AppId,
		// 	SystemUserAccess:   SystemUserAccess,
		// }
	}
	// return *Utils
}

// var Utils = GetEnv()
