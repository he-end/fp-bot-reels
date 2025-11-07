package app

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func FileExist(path string) bool {
	_, err := os.Stat(path)
	return !os.IsNotExist(err)
}

func ConvertToPNG(path string, id string) {
	to := fmt.Sprintf("assets/%v/frame.png", id)
	convert := exec.Command("ffmpeg", "-i", path, "-preset", "ultrafast", to)
	convert.Run()
}
func InputAssetsFrame(id string) {
	for {
		input := ""
		fmt.Print("🟡 input frame : ")
		_, err := fmt.Scanln(&input)
		if err != nil {
			fmt.Println("🔴 input is not valid")
			var garbage string
			fmt.Scanln(&garbage)
			continue
		}
		if input == "" {
			fmt.Println("🔴 input is empty")
			continue
		}

		if !FileExist(input) {
			fmt.Println("🔴 file not found")
			continue
		} else {
			fileExt := filepath.Ext(input)
			if fileExt != ".png" {
				ConvertToPNG(input, id)
				break
			}
			to := fmt.Sprintf("assets/%v/frame.png", id)
			copyFile := exec.Command("cp", input, to)
			copyFile.Run()
			break
		}
	}
	return
}

func ConvertToAAC(path string, id string) {
	to := fmt.Sprintf("assets/%v/sound.m4a", id)
	fmt.Println(path)
	convert := exec.Command("ffmpeg", "-i", path, "-c:a", "aac", to)
	convert.Stderr = os.Stdout
	convert.Stdout = os.Stdout
	convert.Run()
}

func InputAssetsSound(id string) {
	for {
		input := ""
		fmt.Print("🟡 input sound : ")
		_, err := fmt.Scanln(&input)
		if err != nil {
			fmt.Println("🔴 input is not valid")
			var garbage string
			fmt.Scanln(&garbage)
			continue
		}
		if input == "" {
			fmt.Println("🔴 input is empty")
			continue
		}

		if !FileExist(input) {
			fmt.Println("🔴 file not found")
			continue
		} else {
			fileExt := filepath.Ext(input)
			if fileExt != ".m4a" {
				ConvertToAAC(input, id)
				break
			}
			to := fmt.Sprintf("assets/%v/sound.m4a", id)
			copyFile := exec.Command("cp", input, to)
			copyFile.Run()
			break
		}
	}
}
