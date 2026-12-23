package main

import (
	"fmt"
	"os/exec"
	"time"
)

func main() {
	hour := time.Now().Hour()
	var wallpaper string

	if hour >= 18 || hour < 6 {
		wallpaper = "/home/stabl/.config/i3/wallpapers/night.jpg"
	} else {
		wallpaper = "/home/stabl/.config/i3/wallpapers/day.jpg"
	}

	cmd, err := exec.Command("feh", "--bg-scale", wallpaper).Output()

	if err != nil {
		fmt.Println("error loading wallpaper:", err)
	}
	fmt.Println(string(cmd))
}
