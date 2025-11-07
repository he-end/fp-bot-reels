package app

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"strings"
)

type Tags struct {
	Tag []string `json:"tags"`
}

func (tag Tags) WriteTags(id string) {
	path := fmt.Sprintf("data/%v/json/tags.json", id)
	fileTag, _ := json.Marshal(tag)
	writeTagErr := os.WriteFile(path, fileTag, 0644)
	if writeTagErr != nil {
		log.Fatal("🔴 error write file tag")
	}
}

func ReadTag(id string) (tag Tags) {
	path := fmt.Sprintf("data/%v/json/tags.json", id)
	//check exist path
	_, statsFile := os.Stat(path)
	if os.IsNotExist(statsFile) {
		writeErr := ioutil.WriteFile(path, []byte(`{"tags":[]}`), 0664)
		if writeErr != nil {
			log.Fatal("error create file : ", writeErr)
		}
	}
	openFile, _ := os.Open(path)
	decodeErr := json.NewDecoder(openFile).Decode(&tag)
	if decodeErr != nil {
		log.Fatal("🔴 error read file tag")
		return
	}
	return
}

func InputTags() (tag Tags) {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Println("🟡 input tag with space 'comma' or 'space': ")
		scanner.Scan()
		input := scanner.Text()
		if input == "" {
			log.Println("🔴 tag is empty")
			continue
		}
		input = strings.ReplaceAll(input, " ", ",")
		for _, v := range strings.Split(input, ",") {
			if v == "" {
				continue
			}
			tag.Tag = append(tag.Tag, "#"+v)
		}
		// tag = Tags{Tag: strings.Split(input, ",")} //strings.Split(input, ",")
		break
	}
	return
}
