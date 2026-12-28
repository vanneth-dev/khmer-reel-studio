export interface Env {
  YOUTUBE_CLIENT_ID?: string;
  YOUTUBE_CLIENT_SECRET?: string;
  FACEBOOK_APP_ID?: string;
  FACEBOOK_APP_SECRET?: string;
  FACEBOOK_GRAPH_API_VERSION?: string;
  BROKER_STATE_SECRET?: string;
}

interface SignedStatePayload {
  sid: string;
  cb: string;
  exp: number;
}

const YOUTUBE_SCOPES = [
  "https://www.googleapis.com/auth/youtube.upload",
  "https://www.googleapis.com/auth/youtube.readonly",
  "https://www.googleapis.com/auth/youtube.force-ssl",
].join(" ");

const FACEBOOK_SCOPES = [
  "pages_show_list",
  "pages_read_engagement",
  "pages_manage_posts",
  "instagram_basic",
  "instagram_content_publish",
].join(",");

function jsonResponse(data: unknown, status = 200): Response {
  return new Response(JSON.stringify(data), {
    status,
    headers: {
      "Content-Type": "application/json; charset=utf-8",
      "Cache-Control": "no-store",
    },
  });
}

function isAllowedLocalCallback(raw: string): boolean {
  try {
    const u = new URL(raw);
    if (u.protocol !== "http:" && u.protocol !== "https:") return false;
    const host = u.hostname.toLowerCase();
    return host === "127.0.0.1" || host === "localhost" || host === "[::1]";
  } catch {
    return false;
  }
}

function base64UrlEncode(bytes: Uint8Array): string {
  let bin = "";
  for (let i = 0; i < bytes.length; i++) {
    bin += String.fromCharCode(bytes[i]);
  }
  return btoa(bin).replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/g, "");
}

function base64UrlDecode(str: string): Uint8Array {
  const padded = str.replace(/-/g, "+").replace(/_/g, "/") + "===".slice((str.length + 3) % 4);
  const bin = atob(padded);
  const out = new Uint8Array(bin.length);
  for (let i = 0; i < bin.length; i++) {
    out[i] = bin.charCodeAt(i);
  }
  return out;
}

async function hmacSign(secret: string, data: string): Promise<string> {
  const enc = new TextEncoder();
  const key = await crypto.subtle.importKey(
    "raw",
    enc.encode(secret),
    { name: "HMAC", hash: "SHA-256" },
    false,
    ["sign"],
  );
  const sig = await crypto.subtle.sign("HMAC", key, enc.encode(data));
  return base64UrlEncode(new Uint8Array(sig));
}

function getStateSecret(env: Env): string {
  return (
    env.BROKER_STATE_SECRET?.trim() ||
    env.YOUTUBE_CLIENT_SECRET?.trim() ||
    env.FACEBOOK_APP_SECRET?.trim() ||
    ""
  );
}

async function encodeState(env: Env, payload: SignedStatePayload): Promise<string> {
  const secret = getStateSecret(env);
  if (!secret) throw new Error("BROKER_STATE_SECRET is not configured");
  const body = base64UrlEncode(new TextEncoder().encode(JSON.stringify(payload)));
  const sig = await hmacSign(secret, body);
  return `${body}.${sig}`;
}

async function decodeState(env: Env, token: string): Promise<SignedStatePayload | null> {
  const secret = getStateSecret(env);
  if (!secret) return null;
  const parts = token.split(".");
  if (parts.length !== 2) return null;
  const [body, sig] = parts;
  const expected = await hmacSign(secret, body);
  if (sig !== expected) return null;
  try {
    const parsed = JSON.parse(new TextDecoder().decode(base64UrlDecode(body))) as SignedStatePayload;
    if (!parsed.sid || !parsed.cb || !isAllowedLocalCallback(parsed.cb)) return null;
    if (typeof parsed.exp !== "number" || Date.now() > parsed.exp) return null;
    return parsed;
  } catch {
    return null;
  }
}

function redirectToLocal(callbackURL: string, params: Record<string, string>): Response {
  const target = new URL(callbackURL);
  for (const [k, v] of Object.entries(params)) {
    if (v) target.searchParams.set(k, v);
  }
  return Response.redirect(target.toString(), 302);
}

export default {
  async fetch(request: Request, env: Env): Promise<Response> {
    const url = new URL(request.url);
    const path = url.pathname.replace(/\/+$/, "") || "/";

    if (request.method === "GET" && (path === "/" || path === "/health")) {
      return jsonResponse({
        ok: true,
        service: "khmer-reel-studio-oauth-broker",
        providers: {
          youtube: Boolean(env.YOUTUBE_CLIENT_ID && env.YOUTUBE_CLIENT_SECRET),
          facebook: Boolean(env.FACEBOOK_APP_ID && env.FACEBOOK_APP_SECRET),
        },
      });
    }

    // --- YouTube OAuth ---
    if (request.method === "GET" && path === "/auth/youtube/start") {
      if (!env.YOUTUBE_CLIENT_ID || !env.YOUTUBE_CLIENT_SECRET) {
        return jsonResponse({ ok: false, error: "YouTube OAuth is not configured on broker." }, 503);
      }
      const sid = (url.searchParams.get("state") || "").trim();
      const cb = (url.searchParams.get("callback") || "").trim();
      if (!sid || !isAllowedLocalCallback(cb)) {
        return jsonResponse({ ok: false, error: "Invalid state or local callback URL." }, 400);
      }
      const signed = await encodeState(env, { sid, cb, exp: Date.now() + 10 * 60 * 1000 });
      const redirectUri = `${url.origin}/auth/youtube/callback`;
      const authParams = new URLSearchParams({
        client_id: env.YOUTUBE_CLIENT_ID,
        redirect_uri: redirectUri,
        response_type: "code",
        access_type: "offline",
        prompt: "consent",
        scope: YOUTUBE_SCOPES,
        state: signed,
      });
      return Response.redirect(`https://accounts.google.com/o/oauth2/v2/auth?${authParams.toString()}`, 302);
    }

    if (request.method === "GET" && path === "/auth/youtube/callback") {
      const signed = (url.searchParams.get("state") || "").trim();
      const state = await decodeState(env, signed);
      if (!state) {
        return new Response("Session expired or invalid. Please return to Khmer Reel Studio and try again.", {
          status: 400,
          headers: { "Content-Type": "text/plain; charset=utf-8" },
        });
      }
      const errParam = (url.searchParams.get("error") || "").trim();
      const code = (url.searchParams.get("code") || "").trim();
      if (errParam || !code) {
        return redirectToLocal(state.cb, {
          state: state.sid,
          broker: "1",
          error: errParam || "canceled",
        });
      }

      const form = new URLSearchParams({
        code,
        client_id: env.YOUTUBE_CLIENT_ID || "",
        client_secret: env.YOUTUBE_CLIENT_SECRET || "",
        redirect_uri: `${url.origin}/auth/youtube/callback`,
        grant_type: "authorization_code",
      });
      const tokenRes = await fetch("https://oauth2.googleapis.com/token", {
        method: "POST",
        headers: { "Content-Type": "application/x-www-form-urlencoded" },
        body: form.toString(),
      });
      const tok = (await tokenRes.json().catch(() => ({}))) as {
        access_token?: string;
        refresh_token?: string;
        error?: string;
      };
      if (!tokenRes.ok || !tok.access_token) {
        return redirectToLocal(state.cb, {
          state: state.sid,
          broker: "1",
          error: tok.error || "token_exchange_failed",
        });
      }
      return redirectToLocal(state.cb, {
        state: state.sid,
        broker: "1",
        access_token: tok.access_token,
        refresh_token: tok.refresh_token || "",
      });
    }

    if (request.method === "POST" && path === "/auth/youtube/refresh") {
      if (!env.YOUTUBE_CLIENT_ID || !env.YOUTUBE_CLIENT_SECRET) {
        return jsonResponse({ ok: false, error: "YouTube OAuth is not configured on broker." }, 503);
      }
      const body = (await request.json().catch(() => ({}))) as { refresh_token?: string };
      const refreshToken = (body.refresh_token || "").trim();
      if (!refreshToken) {
        return jsonResponse({ ok: false, error: "refresh_token is required." }, 400);
      }
      const form = new URLSearchParams({
        client_id: env.YOUTUBE_CLIENT_ID,
        client_secret: env.YOUTUBE_CLIENT_SECRET,
        refresh_token: refreshToken,
        grant_type: "refresh_token",
      });
      const tokenRes = await fetch("https://oauth2.googleapis.com/token", {
        method: "POST",
        headers: { "Content-Type": "application/x-www-form-urlencoded" },
        body: form.toString(),
      });
      const raw = (await tokenRes.json().catch(() => ({}))) as Record<string, unknown>;
      return jsonResponse(raw, tokenRes.status);
    }

    // --- Meta (Facebook Pages + Linked Instagram) OAuth ---
    if (request.method === "GET" && path === "/auth/facebook/start") {
      if (!env.FACEBOOK_APP_ID || !env.FACEBOOK_APP_SECRET) {
        return jsonResponse({ ok: false, error: "Facebook OAuth is not configured on broker." }, 503);
      }
      const sid = (url.searchParams.get("state") || "").trim();
      const cb = (url.searchParams.get("callback") || "").trim();
      if (!sid || !isAllowedLocalCallback(cb)) {
        return jsonResponse({ ok: false, error: "Invalid state or local callback URL." }, 400);
      }
      const graphVer = (env.FACEBOOK_GRAPH_API_VERSION || "v21.0").trim();
      const signed = await encodeState(env, { sid, cb, exp: Date.now() + 10 * 60 * 1000 });
      const redirectUri = `${url.origin}/auth/facebook/callback`;
      const authParams = new URLSearchParams({
        client_id: env.FACEBOOK_APP_ID,
        redirect_uri: redirectUri,
        response_type: "code",
        scope: FACEBOOK_SCOPES,
        state: signed,
      });
      return Response.redirect(`https://www.facebook.com/${graphVer}/dialog/oauth?${authParams.toString()}`, 302);
    }

    if (request.method === "GET" && path === "/auth/facebook/callback") {
      const signed = (url.searchParams.get("state") || "").trim();
      const state = await decodeState(env, signed);
      if (!state) {
        return new Response("Session expired or invalid. Please return to Khmer Reel Studio and try again.", {
          status: 400,
          headers: { "Content-Type": "text/plain; charset=utf-8" },
        });
      }
      const errParam = (url.searchParams.get("error") || "").trim();
      const code = (url.searchParams.get("code") || "").trim();
      if (errParam || !code) {
        return redirectToLocal(state.cb, {
          state: state.sid,
          broker: "1",
          error: errParam || "canceled",
        });
      }

      const graphVer = (env.FACEBOOK_GRAPH_API_VERSION || "v21.0").trim();
      const exchangeParams = new URLSearchParams({
        client_id: env.FACEBOOK_APP_ID || "",
        client_secret: env.FACEBOOK_APP_SECRET || "",
        redirect_uri: `${url.origin}/auth/facebook/callback`,
        code,
      });
      const shortRes = await fetch(`https://graph.facebook.com/${graphVer}/oauth/access_token?${exchangeParams.toString()}`);
      const shortTok = (await shortRes.json().catch(() => ({}))) as { access_token?: string };
      if (!shortRes.ok || !shortTok.access_token) {
        return redirectToLocal(state.cb, {
          state: state.sid,
          broker: "1",
          error: "token_exchange_failed",
        });
      }

      // Immediately swap for a 60-day long-lived User Access Token so /me/accounts yields never-expiring Page Access Tokens.
      let effectiveToken = shortTok.access_token;
      const longParams = new URLSearchParams({
        grant_type: "fb_exchange_token",
        client_id: env.FACEBOOK_APP_ID || "",
        client_secret: env.FACEBOOK_APP_SECRET || "",
        fb_exchange_token: shortTok.access_token,
      });
      const longRes = await fetch(`https://graph.facebook.com/${graphVer}/oauth/access_token?${longParams.toString()}`);
      if (longRes.ok) {
        const longTok = (await longRes.json().catch(() => ({}))) as { access_token?: string };
        if (longTok.access_token) {
          effectiveToken = longTok.access_token;
        }
      }

      return redirectToLocal(state.cb, {
        state: state.sid,
        broker: "1",
        user_access_token: effectiveToken,
      });
    }

    return jsonResponse({ ok: false, error: "Not found" }, 404);
  },
};
