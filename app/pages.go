package app

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"os"

	"golang.org/x/exp/slices"
)

type DataModelsPages struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Pages []DataModelsPages

func checkPages() bool {
	workDir, _ := os.Getwd()
	_, err := os.Stat(workDir + "/data/pages.json")
	return !os.IsNotExist(err)
}
func (data Pages) WritePagesJSON() {
	if !checkPages() {
		return
	}

	fmt.Println("🟢 write file json")
	dataSet, _ := json.Marshal(data)
	workDir, _ := os.Getwd()
	writeFileErr := ioutil.WriteFile(workDir+"/data/pages.json", dataSet, 0644)
	if writeFileErr != nil {
		log.Fatal(writeFileErr)
	}
	log.Println("🟢 done...")
}

func ReadPagesJSON() (result Pages) {
	if !checkPages() {
		log.Println("🟠 pages.json not found")
		log.Println("🟢 create pages.json")
		// workDir, _ := os.Getwd()
		writeErr := os.WriteFile("data/pages.json", []byte("[]"), 0644)
		if writeErr != nil {
			log.Fatal(writeErr)
		}
		return
	}
	workDir, _ := os.Getwd()
	file, err := os.Open(workDir + "/data/pages.json")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	decodeErr := json.NewDecoder(file).Decode(&result)
	if decodeErr != nil {
		log.Println(decodeErr)
		log.Fatal("error decode")
	}
	return
}

func (data Pages) DeletePage(id string) {
	// dataSet, _ := json.Marshal(data)
	delete := slices.DeleteFunc(data, func(page DataModelsPages) bool {
		return page.ID == id
	})
	delete.WritePagesJSON()
}
