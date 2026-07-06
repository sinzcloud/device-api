package main

import (
	"device-api/api"
	"device-api/repository"
)

func main() {
	repository.Init()
	api.Run()
}
