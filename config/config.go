package config

import (
	
	"encoding/json"
	"fmt"
	"io/ioutil"
)

var (
Token string
BotPrefix string

config *configStruct
)

type configStruct struct {
   Token string `json:"token"`
   BotPrefix string `json:"bot_prefix"`
}
  
func ReadConfig() error {
fmt.Println("Reading config...")

file, err := ioutil.ReadFile("config.json")
if err != nil {
	return fmt.Errorf("Error reading config file: %v", err)
}
	fmt.Println("Config file read successfully.")
err = json.Unmarshal(file, &config)
if err != nil {
	return fmt.Errorf("Error parsing config file: %v", err)
}

Token = config.Token
BotPrefix = config.BotPrefix 

return nil
}