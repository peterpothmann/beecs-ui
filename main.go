package main

import "github.com/peterpothmann/beecs-ui/cli"

func main() {
	//stop := profile.Start(profile.CPUProfile, profile.ProfilePath("."))
	cli.Run()
	//stop.Stop()
}
