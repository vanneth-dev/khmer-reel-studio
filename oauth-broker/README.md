# Khmer Reel Studio — Stateless OAuth Broker

Tiny Cloudflare Worker (\$0/mo free tier) that enables **1-click "Connect YouTube" & "Connect Facebook"** for non-technical desktop users without exposing Google or Meta client secrets inside the desktop binary.

- **Zero user data stored:** Completely stateless. Tokens are handed directly back to the user's local `127.0.0.1` Khmer Reel Studio server and encrypted in their local `studio/studio.db`.
- **Direct uploads:** All videos upload straight from the creator's computer to YouTube and Meta.

## Deploy in 3 Minutes

```bash
cd oauth-broker
npm install
npx wrangler login
npx wrangler secret put BROKER_STATE_SECRET
npx wrangler secret put YOUTUBE_CLIENT_ID
npx wrangler secret put YOUTUBE_CLIENT_SECRET
npx wrangler secret put FACEBOOK_APP_ID
npx wrangler secret put FACEBOOK_APP_SECRET
npx wrangler deploy
```

## Redirect URIs to Register

- **Google Cloud Console (OAuth Web Client):**
  `https://<your-worker-url>/auth/youtube/callback`
- **Meta App Dashboard (Facebook Login):**
  `https://<your-worker-url>/auth/facebook/callback`

## Connect Desktop App to Your Broker

Set in `.env` (for local testing):

```env
OAUTH_BROKER_URL=https://<your-worker-url>
```

Or bake it into release builds with Go ldflags:

```bash
go build -ldflags "-X khmer-reel-studio/go/internal/config.DefaultOAuthBrokerURL=https://<your-worker-url>"
```
