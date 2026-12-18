import { useSyncExternalStore } from "react";

export const API_URL = (
  import.meta.env.VITE_API_URL ||
  (import.meta.env.DEV ? "http://localhost:7979" : window.location.origin)
).replace(/\/$/, "");
export const TOKEN_KEY = "chat_token";
export const USER_KEY = "chat_username";
export const ROLE_KEY = "chat_role";
export const PROFILE_HINT_KEY = "chat_profile_hint_seen";
export const SOUND_MUTE_KEY = "chat_sound_muted";

export const isStaffRole = (role) => role === "head" || role === "admin";
export const isHeadRole = (role) => role === "head";

export const authHeaders = () => {
  const token = localStorage.getItem(TOKEN_KEY);
  return {
    "Content-Type": "application/json",
    ...(token ? { Authorization: `Bearer ${token}` } : {}),
  };
};

export const MIN_PASSWORD_LEN = 6;
export const MAX_MESSAGE_LEN = 1000;
export const MESSAGES_PAGE_SIZE = 50;

/** Client platform for stats: web | pwa-ios | pwa-android */
export const detectClientPlatform = () => {
  if (typeof navigator === "undefined" || typeof window === "undefined") return "web";
  const ua = navigator.userAgent || "";
  const isIOS = /iPad|iPhone|iPod/.test(ua)
    || (navigator.platform === "MacIntel" && navigator.maxTouchPoints > 1);
  const isAndroid = /Android/i.test(ua);
  const isStandalone = window.matchMedia?.("(display-mode: standalone)")?.matches
    || window.navigator.standalone === true;
  if (isStandalone && isIOS) return "pwa-ios";
  if (isStandalone && isAndroid) return "pwa-android";
  return "web";
};

export const openSocket = (path, token = localStorage.getItem(TOKEN_KEY) || "") =>
  new WebSocket(`${API_URL.replace(/^http/, "ws")}${path}`, ["bearer", token]);

export const openPresenceSocket = (token = localStorage.getItem(TOKEN_KEY) || "") => {
  const platform = encodeURIComponent(detectClientPlatform());
  return openSocket(`/ws/presence?platform=${platform}`, token);
};

export const clearSession = () => {
  localStorage.removeItem(TOKEN_KEY);
  localStorage.removeItem(USER_KEY);
  localStorage.removeItem(ROLE_KEY);
};

export const ONLINE_OFF = "#c5cad3";
export const ONLINE_OFF_TEXT = "#9ca3af";
export const ONLINE_DOT_SHADOW = "rgb(224, 229, 236) 0px 0px 0px 1px";
export const NAME_ABBR = "rgb(224, 27, 119)";
export const NOTIFY_BADGE = "rgb(220 43 126 / 87%)";
export const GENDER_BUBBLE = {
  male: { bg: "#dbeafe", shadow: "#a9bfdc" },
  female: { bg: "#fce7f3", shadow: "#e0b4cc" },
};
export const onlineColor = (gender) => {
  if (gender === "male") return "rgb(31 131 255 / 93%)";
  if (gender === "female") return "#f9a8d4";
  return "rgb(38 181 90)";
};

export const formatDateTime = (iso, fallback = "") => {
  if (!iso) return fallback;
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return fallback;
  return d.toLocaleString("uk-UA", {
    day: "2-digit",
    month: "2-digit",
    year: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  });
};

export const NEU_BG = "#e0e5ec";
export const SHADOW_D = "#b8bec7";
export const SHADOW_L = "#ffffff";

export const neu = (inset = false, d = 5, b = 10) => {
  const p = inset ? "inset " : "";
  return `${p}${d}px ${d}px ${b}px ${SHADOW_D}, ${p}-${d}px -${d}px ${b}px ${SHADOW_L}`;
};

export function haptic(ms = 12) {
  try {
    navigator.vibrate?.(ms);
  } catch {
  }
}

export const PANE_DIVIDER = "rgba(163, 177, 198, 0.35)";
export const DESKTOP_QUERY = "(min-width: 900px)";
export const PHONE_QUERY = "(max-width: 480px)";

export function useMediaQuery(query) {
  return useSyncExternalStore(
    (onChange) => {
      const mql = window.matchMedia(query);
      mql.addEventListener("change", onChange);
      return () => mql.removeEventListener("change", onChange);
    },
    () => window.matchMedia(query).matches,
    () => false,
  );
}

export const EMOJIS = [
  "😀", "😃", "😄", "😁", "😅", "😂", "🤣", "😊",
  "😇", "🙂", "😉", "😍", "🥰", "😘", "😗", "😋",
  "😜", "🤪", "😝", "🤑", "🤗", "🤭", "🤫", "🤔",
  "😐", "😑", "😶", "🙄", "😏", "😣", "😥", "😮",
  "😯", "😪", "😫", "🥱", "😴", "😌", "😛", "😓",
  "😕", "🙃", "🫠", "😲", "☹️", "🙁", "😖", "😞",
  "😟", "😤", "😢", "😭", "😦", "😧", "😨", "😩",
  "🤯", "😬", "😰", "😱", "🥵", "🥶", "😳", "🤪",
  "😵", "😡", "😠", "🤬", "😷", "🤒", "🤕", "🤢",
  "👍", "👎", "👏", "🙌", "🤝", "✌️", "🤞", "🤟",
  "🤘", "👌", "🤌", "🤏", "👈", "👉", "👆", "👇",
  "👋", "🤚", "🖐️", "✋", "🖖", "💪", "🙏", "💅",
  "❤️", "🧡", "💛", "💚", "💙", "💜", "🖤", "🤍",
  "💔", "❣️", "💕", "💞", "💓", "💗", "💖", "💘",
  "🔥", "⭐", "✨", "💫", "🎉", "🎊", "🎈", "🎁",
  "✅", "❌", "❓", "❗", "💯", "💢", "💤", "💬",
];

const EDIT_WINDOW_MS = 10 * 60 * 1000;

export function canEditMessage(msg, username) {
  if (!msg || msg.from !== username) return false;
  if (typeof msg.id !== "number") return false;
  const created = new Date(msg.time).getTime();
  if (Number.isNaN(created)) return false;
  return Date.now() - created <= EDIT_WINDOW_MS;
}
