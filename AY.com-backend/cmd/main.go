package main

import (
	"fmt"
	"log"

	"com.AY.com/internal/util"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	err := util.CheckEnvFile()
	if err != nil {
		log.Fatal(err)
	}

	url, err := util.Getenv("BACKEND_URL")
	if err != nil {
		log.Fatal(err)
	}

	port, err := util.Getenv("BACKEND_PORT")
	if err != nil {
		log.Fatal(err)
	}

	url = fmt.Sprintf("%s:%s", url, port)
	log.Output(1, url)

	r.SetTrustedProxies(nil)
	err = r.Run(url)

	if err != nil {
		log.Fatal(err)
	}
}
