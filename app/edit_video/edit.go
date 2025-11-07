package editvideo

import (
	"fmt"
	"log"
	"os"
	"os/exec"
)

func EditVideo(name_video string, new_name string, id string) {
	log.Println("---> start editing")
	// log.Println(name_video)
	workDir, _ := os.Getwd()
	new_name = workDir + "/" + new_name
	frame := fmt.Sprintf("assets/%v/frame.png", id)
	audio := fmt.Sprintf("assets/%v/sound.m4a", id)
	// log.Println(frame)
	// log.Println(audio)

	fcParams := "[1:v]crop=iw:ih*8/10:(iw-iw/2)/2:(ih-ih*8/10)/2," +
		"scale=820:-1," +
		"pad=iw+20:ih+20:10:10:red[main];" +
		"[0:v][main]overlay=(W-w)/2:(H-h)/2[vout];" +
		"[2:a]volume=0.3[aud];" +
		"[aud][1:a]amix=inputs=2:duration=shortest:dropout_transition=2[aout];"

	edit := exec.Command(
		"cpulimit", "-l", "40", "-f", "--",
		"ffmpeg",
		"-i", frame,
		"-i", name_video,
		"-stream_loop", "-1", "-i", audio,
		// "-stream_loop", "-1",
		"-map", "[vout]", "-map", "[aout]",
		"-t", fmt.Sprintf("%v", GetDuration(name_video)-1),
		"-filter_complex", fcParams,
		"-c:v", "libx264", "-preset", "ultrafast", "-crf", "35", // 🔥 Kurangi kualitas sedikit agar lebih cepat
		"-c:a", "aac", "-b:a", "192k",
		"-threads", "1",
		new_name, "-y",
	)
	// edit.Stdout = os.Stdout
	// edit.Stderr = os.Stderr
	cmdErr := edit.Run()

	if cmdErr != nil {
		log.Println(cmdErr)
		log.Fatal("error edit video")
	}
	fmt.Println("on process...")
}
