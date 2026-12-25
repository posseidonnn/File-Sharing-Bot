package main

import (
	"context"
	"html"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// Values saved from the panel override .env.
var (
	mu      sync.RWMutex
	saved   = map[string]string{}
	waiting sync.Map // admin ID -> setting key
	store   *mongo.Collection
)

func loadSettings() {
	var d struct {
		Values map[string]string `bson:"values"`
	}
	store.FindOne(context.Background(), bson.M{"_id": "main"}).Decode(&d)
	mu.Lock()
	defer mu.Unlock()
	if d.Values != nil {
		saved = d.Values
	}
}

func cfg(k string) string {
	mu.RLock()
	defer mu.RUnlock()
	if v, ok := saved[k]; ok {
		return v
	}
	return env(k)
}

func setCfg(k, v string) bool {
	_, err := store.UpdateOne(context.Background(), bson.M{"_id": "main"},
		bson.M{"$set": bson.M{"values." + k: v}}, options.UpdateOne().SetUpsert(true))
	if err != nil {
		return false
	}
	mu.Lock()
	defer mu.Unlock()
	saved[k] = v
	return true
}

func cfgBool(k string) bool { return strings.EqualFold(cfg(k), "true") }

func ids(k string) (out []int64) {
	for _, s := range strings.Fields(cfg(k)) {
		if n := atoi(s); n != 0 {
			out = append(out, n)
		}
	}
	return
}

func isAdmin(id int64) bool { return id == ownerID || slices.Contains(ids("ADMINS"), id) }

func verifyTTL() time.Duration {
	d, err := time.ParseDuration(cfg("VERIFY_EXPIRE"))
	if err != nil || cfg("SHORTENER_URL") == "" || cfg("SHORTENER_API") == "" {
		return 0
	}
	return d
}

func deleteTTL() time.Duration { return time.Duration(atoi(cfg("AUTO_DELETE_TIME"))) * time.Second }

var toggles = []struct{ key, name string }{
	{"JOIN_REQUEST_ENABLED", "Join Request"},
	{"PROTECT_CONTENT", "Protect Content"},
	{"HIDE_CAPTION", "Hide Caption"},
}

var fields = []struct{ key, name, hint string }{
	{"SHORTENER_URL", "Shortener URL", "Send the domain, e.g. example.com"},
	{"SHORTENER_API", "API Key", "Send the API key"},
	{"TUTORIAL_URL", "Tutorial Link", "Send an https link"},
	{"VERIFY_EXPIRE", "Verify Time", "Send 12h, 24h or 0"},
	{"AUTO_DELETE_TIME", "Auto Delete", "Send seconds, 0 = off"},
	{"BUTTON_NAME", "Button Name", "Send the button text"},
	{"BUTTON_URL", "Button URL", "Send an https link"},
	{"START_MESSAGE", "Start Message", "Send HTML text. {first} = user name"},
	{"START_PIC", "Start Pic", "Send a photo or an image URL"},
	{"FORCE_SUB_CHANNELS", "Add Channel", "Make the bot admin there, then send the channel ID"},
	{"ADMINS", "Add Admin", "Send the user ID"},
}

func btn(text, data, style string) M {
	return M{"text": text, "callback_data": data, "style": style}
}

func mainPanel() (string, M) {
	rows := [][]M{}
	row := []M{}
	for _, f := range fields[:9] {
		row = append(row, btn(f.name, "set:"+f.key, "primary"))
		if len(row) == 2 {
			rows = append(rows, row)
			row = []M{}
		}
	}
	if len(row) > 0 {
		rows = append(rows, row)
	}
	for _, t := range toggles {
		state, style := "OFF", "danger"
		if cfgBool(t.key) {
			state, style = "ON", "success"
		}
		rows = append(rows, []M{btn(t.name+": "+state, "tog:"+t.key, style)})
	}
	rows = append(rows,
		[]M{btn("Force Sub Channels", "list:FORCE_SUB_CHANNELS", "success"), btn("Admins", "list:ADMINS", "success")},
		[]M{btn("Close", "close", "danger")})

	show := func(k string) string {
		v := cfg(k)
		if v == "" {
			return "not set"
		}
		if k == "SHORTENER_API" {
			return "set"
		}
		return html.EscapeString(v)
	}
	text := "<b>Control Panel</b>\n\nShortener: " + show("SHORTENER_URL") + "\nAPI key: " + show("SHORTENER_API") +
		"\nVerify time: " + show("VERIFY_EXPIRE") + "\nAuto delete: " + show("AUTO_DELETE_TIME") +
		"\nButton: " + show("BUTTON_NAME") + "\nStart pic: " + map[bool]string{true: "set", false: "not set"}[cfg("START_PIC") != ""]
	return text, M{"inline_keyboard": rows}
}

func listPanel(key string) (string, M) {
	rows := [][]M{}
	for _, id := range ids(key) {
		s := strconv.FormatInt(id, 10)
		rows = append(rows, []M{btn("Remove "+s, "del:"+key+":"+s, "danger")})
	}
	rows = append(rows, []M{btn("Add", "set:"+key, "success"), btn("Back", "home", "primary")})
	title := "<b>Force Sub Channels</b>"
	if key == "ADMINS" {
		title = "<b>Admins</b>"
	}
	return title, M{"inline_keyboard": rows}
}

type Callback struct {
	ID      string   `json:"id"`
	From    User     `json:"from"`
	Message *Message `json:"message"`
	Data    string   `json:"data"`
}

func handleCallback(c *Callback) {
	uid := c.From.ID
	note := ""
	defer func() { api("answerCallbackQuery", M{"callback_query_id": c.ID, "text": note}, nil) }()
	if c.Message == nil {
		return
	}
	// About and its Close button are open to everyone.
	switch c.Data {
	case "about":
		sendAbout(uid)
		return
	case "close":
		api("deleteMessage", M{"chat_id": uid, "message_id": c.Message.ID}, nil)
		return
	}
	if !isAdmin(uid) {
		return
	}
	edit := func(text string, kb M) {
		api("editMessageText", M{"chat_id": uid, "message_id": c.Message.ID, "text": text,
			"parse_mode": "HTML", "reply_markup": kb}, nil)
	}
	p := strings.Split(c.Data, ":")
	if len(p) > 1 && p[1] == "ADMINS" && uid != ownerID {
		note = "Owner only"
		return
	}
	waiting.Delete(uid)
	switch {
	case c.Data == "panel":
		text, kb := mainPanel()
		api("sendMessage", M{"chat_id": uid, "text": text, "parse_mode": "HTML", "reply_markup": kb}, nil)
	case c.Data == "home":
		edit(mainPanel())
	case len(p) == 2 && p[0] == "tog":
		v := "True"
		if cfgBool(p[1]) {
			v = "False"
		}
		setCfg(p[1], v)
		edit(mainPanel())
	case len(p) == 2 && p[0] == "list":
		edit(listPanel(p[1]))
	case len(p) == 3 && p[0] == "del":
		left := []string{}
		for _, id := range ids(p[1]) {
			if s := strconv.FormatInt(id, 10); s != p[2] {
				left = append(left, s)
			}
		}
		setCfg(p[1], strings.Join(left, " "))
		edit(listPanel(p[1]))
	case len(p) == 2 && p[0] == "set":
		for _, f := range fields {
			if f.key == p[1] {
				waiting.Store(uid, f.key)
				kb := [][]M{{btn("Back", "home", "primary")}}
				if f.key != "FORCE_SUB_CHANNELS" && f.key != "ADMINS" {
					kb[0] = append(kb[0], btn("Clear", "clr:"+f.key, "danger"))
				}
				edit(f.hint, M{"inline_keyboard": kb})
			}
		}
	case len(p) == 2 && p[0] == "clr":
		setCfg(p[1], "")
		edit(mainPanel())
	}
}

// takeInput saves the value an admin was asked for.
func takeInput(m *Message, key string) {
	uid := m.From.ID
	v := strings.TrimSpace(m.Text)
	if key == "START_PIC" && len(m.Photo) > 0 {
		v = m.Photo[len(m.Photo)-1].FileID
	}
	valid := v != ""
	switch key {
	case "VERIFY_EXPIRE":
		d, err := time.ParseDuration(v)
		valid = err == nil && d >= 0
	case "AUTO_DELETE_TIME":
		n, err := strconv.Atoi(v)
		valid = err == nil && n >= 0 && n <= 172000
	case "TUTORIAL_URL", "BUTTON_URL":
		valid = strings.HasPrefix(v, "https://")
	case "ADMINS", "FORCE_SUB_CHANNELS":
		id := atoi(v)
		valid = id != 0
		if key == "FORCE_SUB_CHANNELS" && valid {
			var inv struct {
				Link string `json:"invite_link"`
			}
			valid = api("createChatInviteLink", M{"chat_id": id}, &inv) == nil
		}
		if valid && !slices.Contains(ids(key), id) {
			v = strings.TrimSpace(cfg(key) + " " + v)
		} else {
			v = cfg(key)
		}
	}
	if !valid {
		send(uid, "Invalid value, send again or /cancel.", nil)
		return
	}
	if !setCfg(key, v) {
		send(uid, "Could not save, try again.", nil)
		return
	}
	waiting.Delete(uid)
	if key == "SHORTENER_API" {
		api("deleteMessage", M{"chat_id": uid, "message_id": m.ID}, nil)
	}
	text, kb := mainPanel()
	send(uid, "Saved.\n\n"+text, kb)
}

func sendStart(uid int64, name string) {
	msg := cfg("START_MESSAGE")
	if msg == "" {
		msg = "Hello {first}!"
	}
	msg = strings.ReplaceAll(msg, "{first}", html.EscapeString(name))
	rows := [][]M{{btn("About", "about", "primary")}}
	if isAdmin(uid) {
		rows = append(rows, []M{btn("Control Panel", "panel", "success")})
	}
	kb := M{"inline_keyboard": rows}
	if pic := cfg("START_PIC"); pic != "" {
		p := M{"chat_id": uid, "photo": pic, "caption": msg, "parse_mode": "HTML", "reply_markup": kb}
		if api("sendPhoto", p, nil) == nil {
			return
		}
	}
	send(uid, msg, kb)
}

const repoURL = "https://github.com/posseidonnn/File-Sharing-Bot"

func sendAbout(uid int64) {
	text := "<b>About</b>\n\n" +
		"Language: Go\n" +
		"Telegram: Bot API over net/http\n" +
		"Database: MongoDB\n" +
		"Library: mongo-go-driver v2\n" +
		"Credits: @AnnihilusOP"
	send(uid, text, M{"inline_keyboard": [][]M{
		{{"text": "Source Code", "url": repoURL, "style": "success"}},
		{btn("Close", "close", "danger")},
	}})
}
