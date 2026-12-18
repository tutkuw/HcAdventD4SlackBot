package main

import (
	"fmt"
	"log"
	"math/rand"
	"os"
	"strings"

	"github.com/slack-go/slack"
	"github.com/slack-go/slack/slackevents"
	"github.com/slack-go/slack/socketmode"
)

var api *slack.Client

func main() {

	BotToken := os.Getenv("SLACK_BOT_TOKEN")
	AppToken := os.Getenv("SLACK_APP_TOKEN")

	api = slack.New(BotToken, slack.OptionAppLevelToken(AppToken))
	client := socketmode.New(api)
	handler := socketmode.NewSocketmodeHandler(client)

	handler.HandleEvents(slackevents.MemberJoinedChannel, OnJoin)
	handler.HandleEvents(slackevents.Message, OnMessage)
	handler.HandleSlashCommand("/ping", OnPingCmd)

	if err := handler.RunEventLoop(); err != nil {
		log.Fatal(err)
	}

}

func OnPingCmd(evt *socketmode.Event, client *socketmode.Client) {

	client.Ack((*evt.Request))

	cmd, ok := evt.Data.(slack.SlashCommand)
	if !ok {
		return
	}

	reply := fmt.Sprintf("Pong <@%s>!", cmd.UserID)

	_, _, err := api.PostMessage(cmd.ChannelID, slack.MsgOptionText(reply, false))
	if err != nil {
		log.Println(err)
	}

}

func OnMessage(evt *socketmode.Event, client *socketmode.Client) {

	client.Ack(*evt.Request)

	eventAPI, ok := evt.Data.(slackevents.EventsAPIEvent)
	if !ok {

		return //its cooked xD

	}

	ev, ok := eventAPI.InnerEvent.Data.(*slackevents.MessageEvent)
	if !ok {
		return //cooked :sob:
	}
	if ev.BotID != "" || ev.SubType != "" {
		return
	}

	if strings.Contains(strings.ToLower(ev.Text), "i am back") {
		reply := "hi back <@" + ev.User + ">! :yay2:"
		_, _, err := api.PostMessage(ev.Channel, slack.MsgOptionText(reply, false))
		if err != nil {
			log.Println(err)
		}

	}

}

func OnJoin(evt *socketmode.Event, client *socketmode.Client) {

	client.Ack(*evt.Request)

	EventApi, ok := evt.Data.(slackevents.EventsAPIEvent)
	if !ok {
		return //smt got fuc### xD
	}

	ev, ok := EventApi.InnerEvent.Data.(*slackevents.MemberJoinedChannelEvent)
	if !ok {
		return // -||- lol
	}

	welcomes := []string{
		"Welcome to my peak channel mr/mis <@%s>! :yay2:",
		"<@%s> Just Arived!",
		"Welcome <@%s>!",
	}

	msg := fmt.Sprintf(welcomes[rand.Intn(len(welcomes))], ev.User)

	_, _, err := api.PostMessage(ev.Channel, slack.MsgOptionText(msg, false))
	if err != nil {
		log.Printf("Shi is broken xD couldnt send the msg", err)
	}

}
