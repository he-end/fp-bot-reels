package app

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"os"
)

type AdminModels struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func ReadAdminJSON() (result AdminModels) {
	workDir, _ := os.Getwd()
	file, _ := os.Open(workDir + "/data/admin.json")
	defer file.Close()
	readFile, _ := ioutil.ReadAll(file)
	decodeErr := json.Unmarshal(readFile, &result)
	if decodeErr != nil {
		log.Fatal(decodeErr)
		return
	}
	return
}

func WriteAdminJSON(data AdminModels) {
	fmt.Println("====== write file json =======")
	dataSet, _ := json.Marshal(data)
	workDir, _ := os.Getwd()
	writeFileErr := ioutil.WriteFile(workDir+"/data/admin.json", dataSet, 0644)
	if writeFileErr != nil {
		log.Fatal(writeFileErr)
	}
	log.Println("done...")
}
