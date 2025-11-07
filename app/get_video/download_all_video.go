package download

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	editvideo "mybot-reels/app/edit_video"
	geturl "mybot-reels/app/get_url"
	"os"
	"time"
)

type NewVideoModels struct {
	Path     string
	Caption  string
	Duration float64
}
type NewModels []NewVideoModels

func (data NewModels) WriteJSON(id string) {
	fmt.Println("---> write data content json")
	dataSet, _ := json.Marshal(data)
	workDir, _ := os.Getwd()
	writeFileErr := ioutil.WriteFile(workDir+"/data/"+id+"/json/content.json", dataSet, 755)
	if writeFileErr != nil {
		log.Fatal(writeFileErr)
	}
	log.Println("---> done...")
}

func (data NewModels) RemoveIndex() NewModels {
	if len(data) == 0 {
		log.Println("data is empty")
		return NewModels{}
	}
	return data[1:]
}

func DownloadAllVideos(id string) {
	models := NewModels{}
	oldUrl := OpenURL(id)
	for _, list := range oldUrl {
		fileName, x := Downloader(list.VideoUrl, id)
		if !x {
			continue
		}
		tempData := NewVideoModels{
			Path:     fileName,
			Caption:  list.Caption,
			Duration: list.VideoDuaration,
		}
		models = append(models, tempData)
	}
	models.WriteJSON(id)
	return
}

func OpenContent(id string) (result NewModels) {
	workDir, _ := os.Getwd()
	file, _ := os.Open(workDir + "/data/" + id + "/json/content.json")
	defer file.Close()
	readFile, _ := ioutil.ReadAll(file)
	decodeErr := json.Unmarshal(readFile, &result)
	if decodeErr != nil {
		log.Fatal(decodeErr)
		return
	}
	return
}

func GetContent(id string) (file_path string, caption string, x bool) {
	content := OpenContent(id)
	// file_path = content[0].Path
	// workDir, _ := os.Getwd()
	file_path = fmt.Sprintf("data/%v/videos/upload_video.mp4", id)
	// log.Println(len(content))
	if len(content) == 0 {
		log.Println("content is empty, we must download content first, wait for it.")
		geturl.GetDatasetFromAPIFY(id)
		DownloadAllVideos(id)
		content = OpenContent(id)
	}
	// videoToEdit := fmt.Sprintf("%v/data/%v/%v", workDir, id, content[0].Path)
	videoToEdit := content[0].Path
	caption = content[0].Caption
	editvideo.EditVideo(videoToEdit, file_path, id)
	time.Sleep(time.Duration(20) * time.Second)
	defer os.Remove(videoToEdit)
	remove := content.RemoveIndex()
	remove.WriteJSON(id)
	if len(remove) == 0 {
		x = false
	} else {
		x = true
	}
	return
}
