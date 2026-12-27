 <div align="center">

# FILE STORE

**Telegram File Sharing Bot**

A lightweight file store bot built with Go and MongoDB.

<br>

[![Go](https://img.shields.io/badge/Go-Language-00ADD8?style=flat-square&logo=go&logoColor=white)](https://go.dev/)
[![Telegram](https://img.shields.io/badge/Telegram-Bot-26A5E4?style=flat-square&logo=telegram&logoColor=white)](https://core.telegram.org/bots/api)
[![MongoDB](https://img.shields.io/badge/MongoDB-Database-47A248?style=flat-square&logo=mongodb&logoColor=white)](https://www.mongodb.com/)

</div>

---

## Overview

A minimal and efficient Telegram bot for storing and sharing files through unique links.

Powered by Go, MongoDB, and the official Telegram Bot API.

## Features

| Feature | Description |
|:--|:--|
| File Sharing | Single and batch file links |
| Force Subscription | Multiple channels with join request support |
| Verification | URL shortener with configurable expiry |
| Auto Delete | Automatic message deletion with a re-access button |
| Content Protection | Protected content and hidden captions |
| Customization | Custom messages and inline buttons |
| Admin Panel | Manage bot settings without restarting |
| User Management | Broadcast, statistics, ban and unban |

## Tech Stack

- **Language:** Go
- **API:** Telegram Bot API
- **Database:** MongoDB Go Driver v2
- **HTTP:** Standard `net/http`

## Setup

**1. Create a Telegram bot**

Get your bot token from [@BotFather](https://t.me/BotFather).

**2. Configure channels**

Make the bot an administrator in your database channel and force-subscription channels.

**3. Setup MongoDB**

Get a connection URL from [MongoDB Atlas](https://www.mongodb.com/atlas).

## Configuration

Create a `.env` file in the project root.

| Variable | Description |
|:--|:--|
| `BOT_TOKEN` | Bot token |
| `OWNER_ID` | Owner Telegram ID |
| `CHANNEL_ID` | Database channel ID |
| `DATABASE_URL` | MongoDB connection URL |
| `DATABASE_NAME` | Database name (`filestore`) |
| `ADMINS` | Space-separated admin IDs |
| `FORCE_SUB_CHANNELS` | Space-separated channel IDs |
| `JOIN_REQUEST_ENABLED` | Enable join requests |
| `SHORTENER_URL` | Shortener domain |
| `SHORTENER_API` | Shortener API key |
| `TUTORIAL_URL` | Verification tutorial URL |
| `VERIFY_EXPIRE` | Verification expiry (`12h`, `24h`, `0`) |
| `AUTO_DELETE_TIME` | Auto-delete duration in seconds |
| `PROTECT_CONTENT` | Enable content protection |
| `HIDE_CAPTION` | Hide file captions |
| `BUTTON_NAME` | Custom button text |
| `BUTTON_URL` | Custom button URL |
| `START_MESSAGE` | Custom HTML start message (`{first}` supported) |

Required variables: `BOT_TOKEN`, `OWNER_ID`, `CHANNEL_ID`, `DATABASE_URL`.

Boolean values: `True` / `False`.

## Deployment

### Ubuntu VPS

```bash
git clone https://github.com/posseidonnn/File-Sharing-Bot
cd File-Sharing-Bot

# First run: creates .env
./deploy.sh

# Configure .env, then deploy
./deploy.sh

# View logs
./deploy.sh logs
```

### Render

1. Select **New → Blueprint**.
2. Connect the GitHub repository.
3. Configure environment variables.
4. Deploy.

### Koyeb

Create a Web Service from GitHub, select the Dockerfile builder, configure environment variables and deploy.

### Railway

Create a project using **Deploy from GitHub Repo**, configure environment variables and deploy.

### Heroku

```bash
git clone https://github.com/posseidonnn/File-Sharing-Bot
cd File-Sharing-Bot

heroku create
heroku stack:set container
git push heroku main
heroku ps:scale worker=1
```

Configure environment variables in the dashboard before scaling.

> Run only one instance per bot token.

## Control Panel

Access the control panel through `/start`.

- Manage bot settings dynamically.
- Changes apply without restarting.
- Saved settings override `.env` values.
- Only the owner can manage administrators.

## Commands

| Command | Description |
|:--|:--|
| `/start` | Start the bot |
| `/genlink` | Generate a file link |
| `/batch` | Generate batch links |
| `/users` | View registered users |
| `/stats` | View bot statistics |
| `/broadcast` | Broadcast messages |
| `/ban` | Ban users |
| `/unban` | Unban users |

## Credits

Originally developed by [@AnnihilusOP](https://t.me/AnnihilusOP).

---

<div align="center">

**FILE STORE**

*Simple. Efficient. Reliable.*

Built with Go.

</div>
