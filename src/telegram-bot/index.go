package telegram_bot

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

// func SendMessage(text string) error {
// 	data := map[string]interface{}{
// 		"chat_id":    os.Getenv("TELEGRAM_BOT_CHAT_ID"),
// 		"text":       text,
// 		"parse_mode": "markdown",
// 	}

// 	jsonData, err := json.Marshal(data)
// 	if err != nil {
// 		return err
// 	}

// 	req, err := http.NewRequest("POST", os.Getenv("TELEGRAM_BOT_URL")+"/bot"+os.Getenv("TELEGRAM_BOT_TOKEN")+"/sendMessage", bytes.NewBuffer(jsonData))
// 	if err != nil {
// 		return err
// 	}
// 	req.Header.Set("Content-Type", "application/json")
// 	client := &http.Client{}
// 	resp, err := client.Do(req)
// 	if err != nil {
// 		fmt.Println("tele send message fail: " + err.Error())
// 		return err
// 	}
// 	defer resp.Body.Close()

// 	return nil
// }

func SendMessage(text string) error {
    botToken := os.Getenv("DISCORD_BOT_TOKEN")
    channelID := os.Getenv("DISCORD_CHANNEL_ID")
    if botToken == "" || channelID == "" {
        return fmt.Errorf("missing DISCORD_BOT_TOKEN or DISCORD_CHANNEL_ID")
    }

    url := fmt.Sprintf("https://discord.com/api/v10/channels/%s/messages", channelID)
    data := map[string]interface{}{
        "content": text,
    }

    jsonData, err := json.Marshal(data)
    if err != nil {
        return err
    }

    req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
    if err != nil {
        return err
    }
    req.Header.Set("Authorization", "Bot "+botToken)
	req.Header.Set("Content-Type", "application/json")

    client := &http.Client{}
    resp, err := client.Do(req)
    if err != nil {
        return err
    }
    defer resp.Body.Close()

    if resp.StatusCode >= 300 {
        return fmt.Errorf("discord API returned status: %s", resp.Status)
    }

    return nil
}