package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

type M map[string]any

type Chat struct {
	ID   int64  `json:"id"`
	Type string `json:"type"`
}
type User struct {
	ID        int64  `json:"id"`
	FirstName string `json:"first_name"`
}
type Message struct {
	ID    int    `json:"message_id"`
	Chat  Chat   `json:"chat"`
	From  *User  `json:"from"`
	Text  string `json:"text"`
	Reply *Message `json:"reply_to_message"`
	Markup *struct {
		Rows [][]M `json:"inline_keyboard"`
	} `json:"reply_markup"`
	Photo []struct {
		FileID string `json:"file_id"`
	} `json:"photo"`
}
type Update struct {
	ID      int      `json:"update_id"`
	Message *Message `json:"message"`
	Callback *Callback `json:"callback_query"`
	Post     *Message  `json:"channel_post"`
	Join    *struct {
		Chat Chat `json:"chat"`
		From User `json:"from"`
	} `json:"chat_join_request"`
}

var (
	token, botName       string
	ownerID, channelID   int64
	client               = &http.Client{Timeout: 70 * time.Second}
)

func env(k string) string  { return strings.TrimSpace(os.Getenv(k)) }
func atoi(s string) int64  { n, _ := strconv.ParseInt(s, 10, 64); return n }

// api calls a Bot API method and retries on flood wait.
func api(method string, params M, out any) error {
	body, _ := json.Marshal(params)
	for try := 0; ; try++ {
		res, err := client.Post("https://api.telegram.org/bot"+token+"/"+method, "application/json", bytes.NewReader(body))
		if err != nil {
			// do not leak the token in logs
			return fmt.Errorf("%s: network error", method)
		}
		var r struct {
			OK     bool            `json:"ok"`
			Desc   string          `json:"description"`
			Result json.RawMessage `json:"result"`
			Params struct {
				RetryAfter int `json:"retry_after"`
			} `json:"parameters"`
		}
		err = json.NewDecoder(res.Body).Decode(&r)
		res.Body.Close()
		if err != nil {
			return err
		}
		if r.OK {
			if out != nil {
				return json.Unmarshal(r.Result, out)
			}
			return nil
		}
		if r.Params.RetryAfter > 0 && try < 3 {
			time.Sleep(time.Duration(r.Params.RetryAfter) * time.Second)
			continue
		}
		return fmt.Errorf("%s: %s", method, r.Desc)
	}
}

func main() {
	token = env("BOT_TOKEN")
	ownerID, channelID = atoi(env("OWNER_ID")), atoi(env("CHANNEL_ID"))
	if token == "" || ownerID == 0 || channelID == 0 {
		log.Fatal("BOT_TOKEN, OWNER_ID, CHANNEL_ID required")
	}
	if err := initDB(context.Background()); err != nil {
		log.Fatal("mongo: ", err)
	}
	var me struct {
		Username string `json:"username"`
	}
	if err := api("getMe", M{}, &me); err != nil {
		log.Fatal(err)
	}
	botName = me.Username
	go deleteWorker()
	log.Println("started @" + botName)

	offset := 0
	for {
		var ups []Update
		err := api("getUpdates", M{"offset": offset, "timeout": 50,
			"allowed_updates": []string{"message", "chat_join_request", "callback_query", "channel_post"}}, &ups)
		if err != nil {
			log.Println(err)
			time.Sleep(3 * time.Second)
			continue
		}
		for _, u := range ups {
			offset = u.ID + 1
			if u.Join != nil {
				saveJoinRequest(u.Join.Chat.ID, u.Join.From.ID)
			}
			if p := u.Post; p != nil && p.Chat.ID == channelID {
				go addLinkButton(p.ID, p)
			}
			if u.Callback != nil {
				go handleCallback(u.Callback)
			}
			if m := u.Message; m != nil && m.From != nil && m.Chat.Type == "private" {
				go handle(m)
			}
		}
	}
}