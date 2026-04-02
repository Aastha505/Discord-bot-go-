package bot
 import (
 	"fmt"
	"github.com/bwmarrin/discordgo"
	"github.com/Aastha505/discord-ping/config"
  
)

var BotID string
var goBot *discordgo.Session

func Start() {
	goBot,err := discordgo.New("Bot" + config.Token)
    if err != nil {
	fmt.Println("Error creating Discord session: ", err)
	return
} 
u, err:= goBot.User("@me")
if err != nil {
	fmt.Println("Error obtaining account details: ", err)
	return
}
BotID = u.ID

goBot.AddHandler(messageHandler)

err = goBot.Open()
if err != nil {
	fmt.Println("Error opening connection: ", err)
	return
}
fmt.Println("Bot is now running. Press CTRL-C to exit.")
}

func messageHandler(s *discordgo.Session, m *discordgo.MessageCreate) {
	if m.Author.ID == BotID {
		return
	}
	if m.Content == config.BotPrefix + "ping" {
		s.ChannelMessageSend(m.ChannelID, "Pong!")
	}
}