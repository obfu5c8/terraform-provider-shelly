package main

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/obfu5c8/terraform-provider-shelly/pkg/shelly"
)

const HOST = "10.66.202.207"

func main() {

	myDevice := shelly.NewDevice(HOST)

	cfg, err := myDevice.Sys.GetConfig()
	if err != nil {
		log.Fatal(err)
	}

	PrintJson(cfg)

}

func PrintJson(o any) {
	b, err := json.MarshalIndent(o, "", "  ")
	if err != nil {
		panic(err)
	}
	fmt.Printf("%s\n", b)
}
