package main

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/url"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

var started = time.Now()

func send(chat int64, text string, kb any) {
	p := M{"chat_id": chat, "text": text, "parse_mode": "HTML"}
	if kb != nil {
		p["reply_markup"] = kb
	}
	api("sendMessage", p, nil)
}

func urlKeyboard(pairs ...string) M {
	rows := [][]M{}
	for i := 0; i+1 < len(pairs); i += 2 {
		style := "primary"
		switch pairs[i] {
		case "Verify", "Try again", "Get files", "Get files again":
			style = "success"
		}
		rows = append(rows, []M{{"text": pairs[i], "url": pairs[i+1], "style": style}})
	}
	return M{"inline_keyboard": rows}
}

func deepLink(payload string) string { return "https://t.me/" + botName + "?start=" + payload }

// sign stops users from guessing links for other message IDs.
func sign(s string) string {
	h := hmac.New(sha256.New, []byte(token))
	h.Write([]byte(s))
	return hex.EncodeToString(h.Sum(nil))[:16]
}

func fileLink(first, last int) string {
	s := fmt.Sprintf("f_%d_%d", first, last)
	return deepLink(s + "_" + sign(s))
}

func parsePayload(p string) (first, last int, ok bool) {
	i := strings.LastIndex(p, "_")
	if i < 0 || !hmac.Equal([]byte(p[i+1:]), []byte(sign(p[:i]))) {
		return
	}
	n, _ := fmt.Sscanf(p[:i], "f_%d_%d", &first, &last)
	return first, last, n == 2 && first > 0 && last >= first && last-first < 100
}

// postID reads the message ID from a DB channel post link.
func postID(link string) int {
	prefix := fmt.Sprintf("https://t.me/c/%s/", strings.TrimPrefix(fmt.Sprint(channelID), "-100"))
	if !strings.HasPrefix(link, prefix) {
		return 0
	}
	return int(atoi(strings.TrimPrefix(link, prefix)))
}

// missingChannels returns join buttons for channels the user has not joined.
func missingChannels(uid int64) (btns []string) {
	for _, ch := range ids("FORCE_SUB_CHANNELS") {
		var mem struct {
			Status string `json:"status"`
			Member bool   `json:"is_member"`
		}
		err := api("getChatMember", M{"chat_id": ch, "user_id": uid}, &mem)
		s := mem.Status
		if err == nil && (s == "creator" || s == "administrator" || s == "member" || (s == "restricted" && mem.Member)) {
			continue
		}
		req := cfgBool("JOIN_REQUEST_ENABLED")
		if req && hasJoinRequest(ch, uid) {
			continue
		}
		var inv struct {
			Link string `json:"invite_link"`
		}
		api("createChatInviteLink", M{"chat_id": ch, "creates_join_request": req}, &inv)
		if inv.Link != "" {
			btns = append(btns, fmt.Sprintf("Join channel %d", len(btns)+1), inv.Link)
		} else {
			send(ownerID, fmt.Sprintf("Cannot make invite link for %d. Is the bot admin there?", ch), nil)
		}
	}
	return
}

func shorten(long string) (string, error) {
	base := strings.TrimPrefix(strings.TrimSuffix(cfg("SHORTENER_URL"), "/"), "https://")
	res, err := client.Get("https://" + base + "/api?api=" + url.QueryEscape(cfg("SHORTENER_API")) + "&url=" + url.QueryEscape(long))
	if err != nil {
		return "", fmt.Errorf("shortener unreachable")
	}
	defer res.Body.Close()
	var r struct {
		Short string `json:"shortenedUrl"`
	}
	if err := json.NewDecoder(res.Body).Decode(&r); err != nil || r.Short == "" {
		return "", fmt.Errorf("bad shortener response")
	}
	return r.Short, nil
}

func askVerify(uid int64, payload string) {
	b := make([]byte, 12)
	rand.Read(b)
	t := hex.EncodeToString(b)
	setUser(uid, bson.M{"token": t, "token_at": time.Now(), "pending": payload})
	short, err := shorten(deepLink("v_" + t))
	if err != nil {
		send(uid, "Verification is unavailable, try later.", nil)
		return
	}
	btns := []string{"Verify", short}
	if tut := cfg("TUTORIAL_URL"); tut != "" {
		btns = append(btns, "How to verify", tut)
	}
	send(uid, "Please verify to get files. Valid for "+cfg("VERIFY_EXPIRE")+".", urlKeyboard(btns...))
}

func deliver(uid int64, payload string) {
	first, last, ok := parsePayload(payload)
	if !ok {
		send(uid, "Invalid link.", nil)
		return
	}
	if btns := missingChannels(uid); len(btns) > 0 {
		send(uid, "Join first, then try again.", urlKeyboard(append(btns, "Try again", deepLink(payload))...))
		return
	}
	if verifyTTL() > 0 && !isAdmin(uid) && time.Now().After(getUser(uid).Verified) {
		askVerify(uid, payload)
		return
	}
	sent := []int{}
	for id := first; id <= last; id++ {
		p := M{"chat_id": uid, "from_chat_id": channelID, "message_id": id, "protect_content": cfgBool("PROTECT_CONTENT")}
		if cfgBool("HIDE_CAPTION") {
			p["caption"] = ""
		}
		if cfg("BUTTON_NAME") != "" && cfg("BUTTON_URL") != "" {
			p["reply_markup"] = urlKeyboard(cfg("BUTTON_NAME"), cfg("BUTTON_URL"))
		}
		var r struct {
			ID int `json:"message_id"`
		}
		if api("copyMessage", p, &r) == nil {
			sent = append(sent, r.ID)
		}
	}
	if len(sent) == 0 {
		send(uid, "Files not found.", nil)
		return
	}
	if deleteTTL() > 0 {
		deletes.InsertOne(context.Background(), DeleteJob{Chat: uid, Msgs: sent, Payload: payload, At: time.Now().Add(deleteTTL())})
		send(uid, fmt.Sprintf("These files will be deleted in %s. Save them now.", deleteTTL()), nil)
	}
}

// addLinkButton puts the file link under a DB channel post.
func addLinkButton(id int, post *Message) {
	rows := [][]M{}
	if post != nil && post.Markup != nil {
		rows = post.Markup.Rows
	}
	rows = append(rows, []M{{"text": "Get Link", "url": fileLink(id, id), "style": "success"}})
	err := api("editMessageReplyMarkup", M{"chat_id": channelID, "message_id": id,
		"reply_markup": M{"inline_keyboard": rows}}, nil)
	if err != nil {
		log.Println(err)
	}
}

func handle(m *Message) {
	uid := m.From.ID
	u := getUser(uid)
	if u.Banned {
		return
	}
	setUser(uid, bson.M{"seen": time.Now()})
	f := strings.Fields(m.Text)
	cmd := ""
	if len(f) > 0 {
		cmd = f[0]
	}

	if key, ok := waiting.Load(uid); ok && isAdmin(uid) {
		if !strings.HasPrefix(cmd, "/") {
			takeInput(m, key.(string))
			return
		}
		waiting.Delete(uid)
	}

	if cmd == "/start" {
		switch {
		case len(f) < 2:
			sendStart(uid, m.From.FirstName)
		case strings.HasPrefix(f[1], "v_"):
			// under 30s means the shortener page was most likely bypassed
			if u.Token == "" || f[1] != "v_"+u.Token || time.Since(u.TokenAt) < 30*time.Second {
				send(uid, "Verification failed. Open your file link again.", nil)
				setUser(uid, bson.M{"token": ""})
				return
			}
			setUser(uid, bson.M{"token": "", "verified_until": time.Now().Add(verifyTTL())})
			send(uid, "Verified.", urlKeyboard("Get files", deepLink(u.Pending)))
		default:
			deliver(uid, f[1])
		}
		return
	}
	if !isAdmin(uid) {
		return
	}
	ctx := context.Background()
	switch cmd {
	case "/genlink":
		if len(f) == 2 && postID(f[1]) > 0 {
			send(uid, fileLink(postID(f[1]), postID(f[1])), nil)
		} else {
			send(uid, "Use: /genlink post_link", nil)
		}
	case "/batch":
		if len(f) == 3 {
			a, b := postID(f[1]), postID(f[2])
			if a > 0 && b >= a && b-a < 100 {
				send(uid, fileLink(a, b), nil)
				return
			}
		}
		send(uid, "Use: /batch first_link last_link (max 100)", nil)
	case "/users", "/stats":
		n, _ := users.CountDocuments(ctx, bson.M{})
		send(uid, fmt.Sprintf("Users: %d\nUptime: %s", n, time.Since(started).Round(time.Second)), nil)
	case "/ban", "/unban":
		if len(f) == 2 && !isAdmin(atoi(f[1])) && atoi(f[1]) > 0 {
			setUser(atoi(f[1]), bson.M{"banned": cmd == "/ban"})
			send(uid, "Done.", nil)
		}
	case "/broadcast":
		if m.Reply == nil {
			send(uid, "Reply to a message with /broadcast", nil)
			return
		}
		cur, err := users.Find(ctx, bson.M{"banned": bson.M{"$ne": true}})
		if err != nil {
			return
		}
		var all []UserDoc
		cur.All(ctx, &all)
		ok := 0
		for _, x := range all {
			if api("copyMessage", M{"chat_id": x.ID, "from_chat_id": uid, "message_id": m.Reply.ID}, nil) == nil {
				ok++
			}
			time.Sleep(50 * time.Millisecond)
		}
		send(uid, fmt.Sprintf("Sent: %d/%d", ok, len(all)), nil)
	default:
		if strings.HasPrefix(cmd, "/") {
			return
		}
		// any file or message from an admin gets stored
		var r struct {
			ID int `json:"message_id"`
		}
		if err := api("copyMessage", M{"chat_id": channelID, "from_chat_id": uid, "message_id": m.ID}, &r); err != nil {
			send(uid, "Could not save. Is the bot admin in the DB channel?", nil)
			return
		}
		addLinkButton(r.ID, nil)
		send(uid, fileLink(r.ID, r.ID), urlKeyboard("Get Link", fileLink(r.ID, r.ID)))
	}
}