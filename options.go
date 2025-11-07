package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"mybot-reels/app"
	"os"
)

func Deletepages() {
	var success = true
	var exit = false
	for {
		// get list of page from page.json
		newList := []string{}
		readData := app.ReadPagesJSON()
		// if page is empty
		if len(readData) == 0 {
			log.Fatal("🔴 no page")
		}
		// print page
		for i, list := range readData {
			p := fmt.Sprintf("%v). %v 🟢  %v", i, list.ID, list.Name)
			fmt.Println(p)
			newList = append(newList, list.ID)
		}
		fmt.Println("99). exit")
		// choose page
		var idPage int
		for {
			fmt.Println("🟡 input id page : ")
			_, err := fmt.Scan(&idPage)
			if err != nil {
				fmt.Println("error : ", err)
				var garbage int
				fmt.Scanln(&garbage)
				continue
			} else if idPage == 99 {
				exit = true
				break
			} else if idPage >= len(newList) {
				fmt.Println("🔴 input out of list ")
				continue
			}
			break

		}
		var sure string
		for {
			if exit {
				break
			}
			fmt.Println("are you sure want to delete this page from your bot program ? [y/n]")
			_, err := fmt.Scan(&sure)
			if err != nil {
				log.Println("error : ", err)
				var garbage string
				fmt.Scanln(&garbage)
				continue
			}
			if sure == "n" {
				success = false
				fmt.Println("🟠 cancelled.")
				// sure = ""
				// fmt.Scanln(&garbage)
				break
			} else if sure == "y" {
				readData.DeletePage(newList[idPage])
				fmt.Println("🟢 deleted page successfull")
				break
			}
		}
		if exit {
			fmt.Println("exiting program.")
			break
		}
		if success {
			break
		} else {
			continue
		}
	}

}

func ChangeTargetUrl() {
	pages := app.ReadPagesJSON()
	listPage := []string{}
	for i, p := range pages {
		path := fmt.Sprintf("data/%v/json/target_content.json", p.ID)
		t := ""
		targets := app.TargetContent{}

		{
			_, err := os.Stat(path)
			if os.IsNotExist(err) {
				url := app.InputTargetUrl(p.ID)
				url.Save(p.ID)
				t = url.TargetContent
			} else {
				file, _ := os.Open(path)
				defer file.Close()
				decodeErr := json.NewDecoder(file).Decode(&targets)
				if decodeErr != nil {
					log.Fatal("error decode : ", decodeErr)
				}

				if targets.TargetContent == "" {
					url := app.InputTargetUrl(p.ID)
					url.Save(p.ID)
				}
				t = targets.TargetContent
			}
		}
		listPage = append(listPage, p.ID)
		prolouge := fmt.Sprintf("%v). %v	|	%v -> %v", i, p.ID, p.Name, t)
		fmt.Println(prolouge)
	}
	var choose int
	for {

		fmt.Print("choose page that you want change target url : ")
		_, err := fmt.Scan(&choose)
		if err != nil {
			log.Println("must integer input")
			var garbage int
			fmt.Scanln(&garbage)
			continue
		}
		break
	}
	{
		pageIdChoosed := listPage[choose]
		url := app.InputTargetUrl(pageIdChoosed)
		url.Save(pageIdChoosed)
	}
}

func AddTags() {
	// open all page
	pages := app.ReadPagesJSON()
	listPage := []string{}
	for i, p := range pages {
		// pathTag := fmt.Sprintf("data/%v/json/tags.josn", p.ID)
		tag := app.ReadTag(p.ID)
		prolouge := fmt.Sprintf("%v). %v | %v \n%v\n", i, p.Name, p.ID, tag.Tag)
		fmt.Println(prolouge)
		listPage = append(listPage, p.ID)
	}
	var choose int
	for {
		fmt.Print("choose page : ")
		_, err := fmt.Scan(&choose)
		if err != nil {
			fmt.Println("input must int / number.")
			var garbage int
			fmt.Scanln(&garbage)
			continue
		}
		break
	}
	pageIdChoose := listPage[choose]
	// fmt.Println(pageIdChoose)
	{
		openTags := app.ReadTag(pageIdChoose)
		proplouge := fmt.Sprintf("tags of %v", pageIdChoose)
		fmt.Println(proplouge, ": \n ", openTags)
		addtags := app.InputTags()
		addtags.WriteTags(pageIdChoose)
	}

}

var (
	deleteType bool
	changeUrl  bool
	addTags    bool
)

const (
	deleteUsage     = "--delete_page or -d. used for delete page from bot program."
	deleteName      = "delete_page"
	deleteNameShort = "d"

	changeUrlUsage     = "--change_url or -cu. used for change target url instagram that used to content."
	changeUrlName      = "change_url"
	changeUrlNameShort = "cu"

	addTagsUsage     = "--add_tags or -at. used for add tags in every post."
	addTagsName      = "add_tags"
	addTagsNameShort = "at"
)

func Options() {
	flag.BoolVar(&deleteType, deleteName, false, deleteUsage)
	flag.BoolVar(&deleteType, deleteNameShort, false, deleteUsage)
	flag.BoolVar(&changeUrl, changeUrlName, false, changeUrlUsage)
	flag.BoolVar(&changeUrl, changeUrlNameShort, false, changeUrlUsage)
	flag.BoolVar(&addTags, addTagsNameShort, false, addTagsUsage)
	flag.BoolVar(&addTags, addTagsName, false, addTagsUsage)
	flag.Parse()

	flagAction := map[string]func(){
		deleteName:         Deletepages,
		deleteNameShort:    Deletepages,
		changeUrlName:      ChangeTargetUrl,
		changeUrlNameShort: ChangeTargetUrl,
		addTagsName:        AddTags,
		addTagsNameShort:   AddTags,
	}

	if flag.NFlag() == 0 {
		flag.PrintDefaults()
	} else {
		flag.Visit(func(f *flag.Flag) {
			if field, val := flagAction[f.Name]; val {
				field()
			}
		})
	}
}
