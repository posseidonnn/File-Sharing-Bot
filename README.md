# File Store Bot

A minimal Telegram file store bot written in Go.

## Features

- Single and batch file links
- Multiple force-sub channels, with join request support
- URL shortener verification (12h, 24h, any duration)
- Auto delete with a "Get files again" button
- Protect content, hide caption, custom button
- Broadcast, stats, ban and unban

## Built With

- [Go](https://go.dev)
- [Telegram Bot API](https://core.telegram.org/bots/api), called with the standard `net/http` package
- [MongoDB Go Driver v2](https://github.com/mongodb/mongo-go-driver)

## Setup

1. Create a bot with [@BotFather](https://t.me/BotFather).
2. Make the bot admin in your DB channel and force-sub channels.
3. Get a MongoDB URL ([Atlas](https://www.mongodb.com/atlas) for cloud hosts).

## Variables

| Name | Description |
| --- | --- |
| `BOT_TOKEN` | Bot token (required) |
| `OWNER_ID` | Your Telegram ID (required) |
| `CHANNEL_ID` | DB channel ID (required) |
| `DATABASE_URL` | MongoDB URL (required) |
| `DATABASE_NAME` | Default `filestore` |
| `ADMINS` | Space separated user IDs |
| `FORCE_SUB_CHANNELS` | Space separated channel IDs |
| `JOIN_REQUEST_ENABLED` | `True` or `False` |
| `SHORTENER_URL` | Shortener domain |
| `SHORTENER_API` | Shortener API key |
| `TUTORIAL_URL` | How-to-verify link |
| `VERIFY_EXPIRE` | `12h`, `24h`, `0` to disable |
| `AUTO_DELETE_TIME` | Seconds, `0` to disable |
| `PROTECT_CONTENT` | `True` or `False` |
| `HIDE_CAPTION` | `True` or `False` |
| `BUTTON_NAME`, `BUTTON_URL` | Button under files |
| `START_MESSAGE` | HTML, supports `{first}` |

## Deploy

Run only one instance per bot token.

**VPS (Ubuntu)**

```bash
git clone https://github.com/posseidonnn/File-Sharing-Bot
cd File-Sharing-Bot
./deploy.sh        # first run creates .env
./deploy.sh        # run again after filling it
./deploy.sh logs
```

**Render:** New > Blueprint, select the repo, then add the variables. Free web services sleep when idle, so ping the service URL regularly.

**Koyeb:** Create a Web Service from GitHub, choose the Dockerfile builder, add the variables.

**Railway:** New Project > Deploy from GitHub repo, add the variables.

**Heroku**

```bash
git clone https://github.com/posseidonnn/File-Sharing-Bot
cd File-Sharing-Bot
heroku create
heroku stack:set container
git push heroku main
heroku ps:scale worker=1
```

Set variables in the dashboard before scaling.

## Control Panel

Admins send `/start` and tap **Control Panel** to change settings without a restart. Saved values override `.env`. Only the owner can manage admins.

## Commands

`/start` `/genlink` `/batch` `/users` `/stats` `/broadcast` `/ban` `/unban`

## Credits

[@AnnihilusOP](https://t.me/AnnihilusOP)
