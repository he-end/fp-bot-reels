package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"mybot-reels/app"
	gettoken "mybot-reels/app/upload_reels/get_token"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"time"

	"github.com/joho/godotenv"
)

func ClearScreen() {
	if runtime.GOOS == "windows" {
		cmd := exec.Command("cmd", "/c", "cls")
		cmd.Stdout = os.Stdout
		cmd.Run()
	} else {
		cmd := exec.Command("clear")
		cmd.Stdout = os.Stdout
		cmd.Run()
	}
}

func CheckSpecificPath(path string) bool {
	workDir, _ := os.Getwd()
	_, err := os.Stat(workDir + "/" + path)
	return !os.IsNotExist(err)
}
func CreatePath(path string) {
	os.Mkdir(path, 0755)
}
func CreateFile(path string) {
	err := os.WriteFile(path, []byte("[]"), 0644)
	if err != nil {
		log.Fatal(err)
	}
}
func CheckAllPath() {
	ClearScreen()
	fmt.Println("🟡 load .env")
	app.GetEnv()
	// for {
	// if !CheckSpecificPath(".env") {
	// godotenv.Load()
	// time.Sleep(1 * time.Second)
	// continue
	// }
	// godotenv.Load(".env")
	// break
	// }
	var thePagesAdd = app.Pages{}
	// =================== >>> check directory assets <<< ===================

	assets := CheckSpecificPath("assets")
	if !assets {
		CreatePath("assets")
	}
	// =================== >>> check directory data <<< ===================

	data := CheckSpecificPath("data")
	if !data {
		CreatePath("data")
	}

	// =================== >>> get list page <<< ===================
	readDataPageJSON := app.ReadPagesJSON()
	listPage := []string{}
	if len(readDataPageJSON) > 0 {
		for _, v := range readDataPageJSON {
			listPage = append(listPage, v.ID)
		}
	}

	runGetToken := gettoken.GetAccessTokenModels{
		EndPoint:    fmt.Sprintf("%v/%v/accounts", app.Utils.BaseUrlGraphApi, app.Utils.UserID),
		AccessToken: app.Utils.SystemUserAccess,
	}
	listOfToken, err := runGetToken.GetAccessToken()
	if err != nil {
		fmt.Printf("please check your assets or pages of user. if you sure he have the page, please check the TOKEN in '.env' file, where if it isnt correct, the program cant run.\n ifyou are not sure TOKEN is correct, you can remove '.env' file, and run $./setup again.\n\n")
		log.Fatal(err)
	}
	if len(listOfToken.Data) == 0 {
		fmt.Printf("please check your assets or pages of user. if you sure he have the page, please check the TOKEN in '.env' file, where if it isnt correct, the program cant run.\n ifyou are not sure TOKEN is correct, you can remove '.env' file, and run $./setup again.\n\n")
		log.Fatal("no page❌❌")
	}

	for _, list := range listOfToken.Data {
		ClearScreen()
		id := list.ID
		if app.Contains(listPage, id) {
			thePagesAdd = append(thePagesAdd, app.DataModelsPages{ID: id, Name: list.Name})
		}
		endpoint := fmt.Sprintf("\r🔴🟠🟡🟢🕐 [ %v | %v ] 🕐🟢🟡🟠🔴", id, list.Name)
		fmt.Println(endpoint)
		// =================== >>> check directory assets <<< ===================
		{
			// >>>>>>>>>> check directory id in assets
			Dir := fmt.Sprintf("assets/%v", id)
			idExist := CheckSpecificPath(Dir)
			log.Println(id, list.Name)
			// check id exist
			if !idExist || !app.Contains(listPage, id) {
				addPage := ""
				fmt.Println("🟡 add page to the bot ? y/n")
				fmt.Scan(&addPage)
				if addPage == "n" {
					continue
				}
				thePagesAdd = append(thePagesAdd, app.DataModelsPages{ID: id, Name: list.Name})
				CreatePath(Dir)
			}
		}

		{
			// >>>>>>>>>> check frame in assets/id/frame.png
			frame := fmt.Sprintf("assets/%v/frame.png", id)
			idExist := CheckSpecificPath(frame)
			if !idExist {
				app.InputAssetsFrame(id)
			}
		}

		{
			// >>>>>>>>>> check sound in assets/id/sound.aac
			sound := fmt.Sprintf("assets/%v/sound.m4a", id)
			idExist := CheckSpecificPath(sound)
			if !idExist {
				app.InputAssetsSound(id)
			}
		}

		{
			// >>>>>>>>>> check directory id in data
			dataDir := fmt.Sprintf("data/%v", id)
			checkIDinData := CheckSpecificPath(dataDir)
			if !checkIDinData {

				CreatePath(dataDir)
			}
		}

		{
			// >>>>>>> check directory json in data
			jsonDir := fmt.Sprintf("data/%v/json", id)
			idExist := CheckSpecificPath(jsonDir)
			if !idExist {

				CreatePath(jsonDir)
			}
		}

		{
			// check target_content.json
			targetContentPath := fmt.Sprintf("data/%v/json/target_content.json", id)
			idExist := CheckSpecificPath(targetContentPath)
			if !idExist {
				inputTarget := app.InputTargetUrl(id)
				inputTarget.Save(id)
			}
		}

		{
			// check content.json
			contentPath := fmt.Sprintf("data/%v/json/content.json", id)
			idExist := CheckSpecificPath(contentPath)
			if !idExist {
				CreateFile(contentPath)
			}
		}

		{
			// check urls.json
			urlsPath := fmt.Sprintf("data/%v/json/urls.json", id)
			idExist := CheckSpecificPath(urlsPath)
			if !idExist {

				CreateFile(urlsPath)
			}
		}

		{
			// check tag
			tagPath := fmt.Sprintf("data/%v/json/tags.json", id)
			existTag := CheckSpecificPath(tagPath)
			if !existTag {
				prolouge := fmt.Sprintf("🟢 create tags for %v ]", list.Name)
				log.Println(prolouge)
				log.Println("🟡 input text with separate comma (,) or space : ")
				newTag := app.InputTags()
				newTag.WriteTags(id)
			}
		}

		{
			// >>>>>>>>>> check directory videos in data/id
			videos := fmt.Sprintf("data/%v/videos", id)
			idExist := CheckSpecificPath(videos)
			if !idExist {
				CreatePath(videos)
			}
		}

	}
	ClearScreen()
	if len(thePagesAdd) > 0 {
		thePagesAdd.WritePagesJSON()
	}

}

type me struct {
	ID string `json:"id"`
}

func GetUserID(system_user_access string) (id string) {
	urls := fmt.Sprintf("https://graph.facebook.com/v22.0/me?fields=id&access_token=%v", system_user_access)
	resp, _ := http.Get(urls)
	models := me{}
	decodelErr := json.NewDecoder(resp.Body).Decode(&models)
	if decodelErr != nil {
		log.Fatal("🔴error get user id")
	}
	return models.ID
}
func CreateEnv() {
	idExist := CheckSpecificPath(".env")
	if idExist {
		return
	}

	TOKEN_APIFY := ""
	SECRET_APP := ""
	// APP_ID := ""
	SYSTEM_USER_ACCESS := ""

	fmt.Println("🟡 input token apify")
	fmt.Scan(&TOKEN_APIFY)

	fmt.Println("🟡 input secret app META")
	fmt.Scan(&SECRET_APP)

	// fmt.Println("🟡 input app id META")
	// fmt.Scan(&APP_ID)

	fmt.Println("🟡 input system user access META")
	fmt.Scan(&SYSTEM_USER_ACCESS)

	// CreateFile(".env")
	env := fmt.Sprintf(`BASE_URL_APIFY= "https://api.apify.com/v2"
URL_NEW_DATASET_APIFY="https://api.apify.com/v2/acts/shu8hvrXbJbY3Eb9W/runs"
TOKEN_APIFY="%v"
#GRAPH API
BASE_URL_GRAPH_API="https://graph.facebook.com/v22.0"
USER_ID="%v"
SECRET_APP="%v"
SYSTEM_USER_ACCESS="%v"`,
		// APP_ID="%v" // before its include env string

		TOKEN_APIFY,
		GetUserID(SYSTEM_USER_ACCESS),
		SECRET_APP,
		// APP_ID,
		SYSTEM_USER_ACCESS)
	writeErr := ioutil.WriteFile(".env", []byte(env), 0644)
	if writeErr != nil {
		// log.Println("error disini")
		log.Fatal(writeErr)
	}
	time.Sleep(time.Duration(3) * time.Second)
	// Reload .env setelah dibuat
	err := godotenv.Load()
	if err != nil {
		log.Println("❌ Gagal memuat ulang .env setelah dibuat!")
		time.Sleep(time.Duration(3) * time.Second)
	}

	log.Println("✅ .env berhasil dimuat ulang!")
	time.Sleep(time.Duration(3) * time.Second)
	return
}
