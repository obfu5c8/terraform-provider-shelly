package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log"

	"github.com/obfu5c8/terraform-provider-shelly/pkg/shelly"
)

const HOST = "10.66.202.207"

func main() {

	myDevice := shelly.NewDevice(fmt.Sprintf("http://%s/rpc", HOST))

	var SCRIPT_ID = 1
	scriptExists := true

	//// Try to stop the script
	///////////////////////////////////////////////////////
	log.Println("Trying to stop script")
	_, err := myDevice.Script.Stop(SCRIPT_ID)
	if err != nil {
		switch {
		case errors.Is(err, shelly.ErrNotFound):
			// Script doesn't exist, we need to create it
			scriptExists = false
		default:
			// Unexpected error, bail out
			log.Fatal(fmt.Errorf("failed to stop script: %w", err))
			return
		}
	}

	//// Create the script if it doesn't exist yet
	///////////////////////////////////////////////////////

	if !scriptExists {
		log.Println("Script doesn't exist, we need to create it")

		res, err := myDevice.Script.Create("Alans Test Script")
		if err != nil {
			log.Fatal(fmt.Errorf("failed to create script: %w", err))
			return
		}
		fmt.Println("---")
		PrintJson(res)
		log.Printf("Created script #%d\n", res.Id)
		SCRIPT_ID = res.Id
	}

	//// Push the code to the script
	///////////////////////////////////////////////////////
	var code = bytes.NewBuffer([]byte("console.log('hello world');"))
	_, err = myDevice.Script.PutLongCode(SCRIPT_ID, code)
	if err != nil {
		log.Fatal(fmt.Errorf("failed to update code: %w", err))
	}

	//// Enable the script to run on startup
	//////////////////////////////////////////////////////
	_, err = myDevice.Script.SetEnabled(SCRIPT_ID, true)
	if err != nil {
		log.Fatal(fmt.Errorf("failed to enable script: %w", err))
	}

	//// Start the script
	//////////////////////////////////////////////////////
	_, err = myDevice.Script.Start(SCRIPT_ID)
	if err != nil {
		log.Fatal(fmt.Errorf("failed to enable script: %w", err))
	}

}

func PrintJson(o any) {
	b, err := json.MarshalIndent(o, "", "  ")
	if err != nil {
		panic(err)
	}
	fmt.Printf("%s\n", b)
}
