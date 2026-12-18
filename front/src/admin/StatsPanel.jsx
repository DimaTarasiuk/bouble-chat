import { useEffect, useState } from "react";
import { API_URL, authHeaders, formatDateTime, NEU_BG, neu, onlineColor } from "../shared.js";

const ACCENT = "#6b8fb5";
const PINK = "#c084a0";
const MUTED = "#9ca3af";
const TEXT = "#4b5563";

const PLATFORM_ORDER = [
  { key: "web", label: "web" },
  { key: "pwa-ios", label: "pwa-ios" },
  { key: "pwa-android", label: "pwa-android" },
  { key: "ios", label: "ios" },
  { key: "android", label: "android" },
  { key: "windows", label: "windows" },
  { key: "mac", label: "mac" },
];

function LinkButton({ onClick, children, disabled }) {
  return (
    <button
      type="button"
      className="neu-press-soft"
      onClick={onClick}
      disabled={disabled}
      style={{
        border: "none", background: "transparent", cursor: "pointer", padding: 0,
        fontFamily: "'Nunito', sans-serif", fontSize: 12, fontWeight: 700, color: ACCENT,
      }}
    >
      {children}
    </button>
  );
}

async function fetchJSON(path) {
  const res = await fetch(`${API_URL}${path}`, { headers: authHeaders() });
  const data = await res.json().catch(() => null);
  if (!res.ok) {
    throw new Error((data && data.error) || `HTTP ${res.status}`);
  }
  if (data == null) throw new Error("empty response");
  return data;
}

const genderSign = (g) => (g === "female" ? "♀" : g === "male" ? "♂" : "?");
const seekSign = (g) => (g === "female" ? "♀" : g === "male" ? "♂" : "∗");

function personLabel(p, kind) {
  if (kind.startsWith("random_")) {
    const me = `${genderSign(p.gender)} ${p.age || ""}`.trim();
    const seek = `${seekSign(p.seek_gender)} ${p.seek_age || ""}`.trim();
    return `${me} → ${seek}`;
  }
  return p.username || "—";
}

function personMeta(p, kind) {
  if (kind === "random_online" || kind === "random_total") return p.status || "";
  if (kind.startsWith("messages")) return `${p.messages ?? 0} пов.`;
  if (kind === "logins_platform" || kind === "logins_total") {
    const bits = [];
    if (p.today || p.status === "today") bits.push("today");
    if (p.platform) bits.push(p.platform);
    return bits.join(" · ");
  }
  if (kind.startsWith("opens") && p.platform) {
    return `${p.platform}${p.created_at ? ` · ${formatDateTime(p.created_at)}` : ""}`;
  }
  if (kind === "logins_today" && p.platform) return p.platform;
  if (p.created_at) return formatDateTime(p.created_at);
  if (p.last_seen) return formatDateTime(p.last_seen);
  return "";
}

function DetailList({ items, kind, loading, error }) {
  if (loading) {
    return (
      <div style={{ padding: "12px 4px", fontSize: 12, fontWeight: 600, color: MUTED }}>
        Завантаження...
      </div>
    );
  }
  if (error) {
    return (
      <div style={{ padding: "12px 4px", fontSize: 12, fontWeight: 700, color: PINK }}>
        {error}
      </div>
    );
  }
  if (!items.length) {
    return (
      <div style={{ padding: "12px 4px", fontSize: 12, fontWeight: 600, color: MUTED }}>
        Порожньо
      </div>
    );
  }
  return (
    <div style={{ display: "flex", flexDirection: "column", gap: 2, paddingTop: 4, maxHeight: 280, overflowY: "auto" }}>
      {items.map((p, i) => {
        const meta = personMeta(p, kind);
        return (
          <div
            key={`${p.username || ""}-${p.status || ""}-${p.age || ""}-${p.seek_age || ""}-${i}`}
            style={{
              display: "flex",
              alignItems: "center",
              gap: 10,
              padding: "8px 6px",
              borderRadius: 12,
            }}
          >
            <span style={{
              width: 8, height: 8, borderRadius: "50%", flexShrink: 0,
              background: onlineColor(p.gender),
            }} />
            <span style={{
              flex: 1, minWidth: 0, fontSize: 13, fontWeight: 700, color: TEXT,
              overflow: "hidden", textOverflow: "ellipsis", whiteSpace: "nowrap",
            }}>
              {personLabel(p, kind)}
            </span>
            {meta && (
              <span style={{ fontSize: 11, fontWeight: 700, color: MUTED, flexShrink: 0 }}>
                {meta}
              </span>
            )}
          </div>
        );
      })}
    </div>
  );
}

function formatAvg(n) {
  if (n == null || Number.isNaN(Number(n))) return "—";
  const v = Number(n);
  return Number.isInteger(v) ? String(v) : v.toFixed(1);
}

function formatBytes(n) {
  const b = Number(n);
  if (!Number.isFinite(b) || b < 0) return "—";
  if (b < 1024) return `${Math.round(b)} B`;
  if (b < 1024 * 1024) return `${(b / 1024).toFixed(b < 10 * 1024 ? 1 : 0)} KB`;
  if (b < 1024 * 1024 * 1024) return `${(b / (1024 * 1024)).toFixed(b < 10 * 1024 * 1024 ? 2 : 1)} MB`;
  return `${(b / (1024 * 1024 * 1024)).toFixed(2)} GB`;
}

function MetricRow({ label, value, open, onToggle, children, expandable = true }) {
  const body = (
    <>
      <div style={{ flex: 1, minWidth: 0 }}>
        <div style={{ fontSize: 13, fontWeight: 700, color: TEXT }}>{label}</div>
      </div>
      <div style={{ fontSize: 18, fontWeight: 800, color: ACCENT, fontVariantNumeric: "tabular-nums" }}>
        {value}
      </div>
      {expandable ? (
        <span style={{
          fontSize: 12, fontWeight: 800, color: MUTED, width: 14, textAlign: "center",
          transform: open ? "rotate(90deg)" : "none",
          transition: "transform 0.15s ease",
        }}>›</span>
      ) : (
        <span style={{ width: 14 }} />
      )}
    </>
  );

  return (
    <div style={{
      borderBottom: `1px solid rgba(163,177,198,0.28)`,
    }}>
      {expandable ? (
        <button
          type="button"
          className="neu-press-soft"
          onClick={onToggle}
          style={{
            width: "100%",
            display: "flex",
            alignItems: "center",
            gap: 12,
            padding: "14px 4px",
            border: "none",
            background: "transparent",
            cursor: "pointer",
            fontFamily: "'Nunito', sans-serif",
            textAlign: "left",
          }}
        >
          {body}
        </button>
      ) : (
        <div style={{
          width: "100%",
          display: "flex",
          alignItems: "center",
          gap: 12,
          padding: "14px 4px",
          fontFamily: "'Nunito', sans-serif",
        }}>
          {body}
        </div>
      )}
      {expandable && open && (
        <div style={{ padding: "0 2px 12px 4px" }}>
          {children}
        </div>
      )}
    </div>
  );
}

function Section({ title, children }) {
  return (
    <div style={{
      borderRadius: 20,
      background: NEU_BG,
      boxShadow: neu(false, 4, 10),
      padding: "6px 14px 4px",
    }}>
      {title && (
        <div style={{
          fontSize: 11, fontWeight: 800, color: ACCENT,
          letterSpacing: "0.04em", textTransform: "uppercase",
          padding: "10px 4px 4px",
        }}>
          {title}
        </div>
      )}
      {children}
    </div>
  );
}

export default function StatsPanel({ wide = false }) {
  const [stats, setStats] = useState(null);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(true);
  const [reloadKey, setReloadKey] = useState(0);
  const [openKey, setOpenKey] = useState(null);
  const [detail, setDetail] = useState({ items: [], loading: false, error: "" });

  useEffect(() => {
    let cancelled = false;
    setLoading(true);
    fetchJSON("/api/admin/stats")
      .then((data) => {
        if (cancelled) return;
        setStats(data);
        setError("");
      })
      .catch((err) => {
        if (!cancelled) {
          const detail = err?.message && err.message !== "Failed to fetch"
            ? err.message
            : "";
          setError(detail
            ? `Не вдалося завантажити статистику (${detail})`
            : "Не вдалося завантажити статистику");
        }
      })
      .finally(() => {
        if (!cancelled) setLoading(false);
      });
    return () => { cancelled = true; };
  }, [reloadKey]);

  useEffect(() => {
    if (!openKey) {
      setDetail({ items: [], loading: false, error: "" });
      return undefined;
    }
    let cancelled = false;
    const [kind, platform] = openKey.split("|");
    const q = new URLSearchParams({ kind });
    if (platform) q.set("platform", platform);
    setDetail({ items: [], loading: true, error: "" });
    fetchJSON(`/api/admin/stats/detail?${q}`)
      .then((data) => {
        if (cancelled) return;
        setDetail({ items: Array.isArray(data) ? data : [], loading: false, error: "" });
      })
      .catch(() => {
        if (!cancelled) setDetail({ items: [], loading: false, error: "Не вдалося завантажити" });
      });
    return () => { cancelled = true; };
  }, [openKey, reloadKey]);

  const load = () => setReloadKey((k) => k + 1);

  const toggle = (key) => setOpenKey((cur) => (cur === key ? null : key));

  const loginsToday = stats?.logins_today || {};
  const loginsTotal = stats?.logins_total || {};
  const regs = stats?.registrations || {};
  const opens = stats?.opens || {};
  const msgs = stats?.messages || {};
  const random = stats?.random || {};

  const randomSection = (
    <Section title="RANDOM">
      <MetricRow
        label="random waiting"
        value={random.waiting ?? "—"}
        open={openKey === "random_waiting"}
        onToggle={() => toggle("random_waiting")}
      >
        <DetailList items={detail.items} kind="random_waiting" loading={detail.loading} error={detail.error} />
      </MetricRow>
      <MetricRow
        label="random online now"
        value={random.online_now ?? random.total ?? "—"}
        open={openKey === "random_online"}
        onToggle={() => toggle("random_online")}
      >
        <DetailList items={detail.items} kind="random_online" loading={detail.loading} error={detail.error} />
      </MetricRow>
    </Section>
  );

  const registeredSection = (
    <Section title="REGISTERED">
      <MetricRow
        label="online"
        value={stats?.online_now ?? "—"}
        open={openKey === "online"}
        onToggle={() => toggle("online")}
      >
        <DetailList items={detail.items} kind="online" loading={detail.loading} error={detail.error} />
      </MetricRow>
      <MetricRow
        label="registered today"
        value={regs.today ?? "—"}
        open={openKey === "registrations_today"}
        onToggle={() => toggle("registrations_today")}
      >
        <DetailList items={detail.items} kind="registrations_today" loading={detail.loading} error={detail.error} />
      </MetricRow>
      <MetricRow
        label="registered total"
        value={regs.total ?? "—"}
        open={openKey === "registrations_total"}
        onToggle={() => toggle("registrations_total")}
      >
        <DetailList items={detail.items} kind="registrations_total" loading={detail.loading} error={detail.error} />
      </MetricRow>
      <MetricRow
        label="opens today"
        value={opens.today ?? 0}
        open={openKey === "opens_today"}
        onToggle={() => toggle("opens_today")}
      >
        <DetailList items={detail.items} kind="opens_today" loading={detail.loading} error={detail.error} />
      </MetricRow>
      <MetricRow
        label="opens total"
        value={opens.total ?? 0}
        open={openKey === "opens_total"}
        onToggle={() => toggle("opens_total")}
      >
        <DetailList items={detail.items} kind="opens_total" loading={detail.loading} error={detail.error} />
      </MetricRow>
    </Section>
  );

  const messagesSection = (
    <Section title="MESSAGES">
      <MetricRow
        label="messages today"
        value={msgs.today ?? "—"}
        open={openKey === "messages_today"}
        onToggle={() => toggle("messages_today")}
      >
        <DetailList items={detail.items} kind="messages_today" loading={detail.loading} error={detail.error} />
      </MetricRow>
      <MetricRow
        label="messages total"
        value={msgs.total ?? "—"}
        open={openKey === "messages_total"}
        onToggle={() => toggle("messages_total")}
      >
        <DetailList items={detail.items} kind="messages_total" loading={detail.loading} error={detail.error} />
      </MetricRow>
      <MetricRow
        label="messages avg/day"
        value={formatAvg(msgs.avg_day)}
        expandable={false}
      />
      <MetricRow
        label="messages avg/month"
        value={formatAvg(msgs.avg_month)}
        expandable={false}
      />
      <MetricRow
        label="messages size today"
        value={formatBytes(msgs.bytes_today)}
        expandable={false}
      />
      <MetricRow
        label="messages size total"
        value={formatBytes(msgs.bytes_total)}
        expandable={false}
      />
    </Section>
  );

  const platformsSection = (
    <Section title="PLATFORMS (SINCE TRACKING / TODAY)">
      {PLATFORM_ORDER.map((p) => {
        const key = `logins_platform|${p.key}`;
        const isOpen = openKey === key;
        const total = loginsTotal[p.key] ?? 0;
        const today = loginsToday[p.key] ?? 0;
        return (
          <MetricRow
            key={p.key}
            label={p.label}
            value={`${total} / ${today}`}
            open={isOpen}
            onToggle={() => toggle(key)}
          >
            <DetailList
              items={detail.items}
              kind="logins_platform"
              loading={detail.loading}
              error={detail.error}
            />
          </MetricRow>
        );
      })}
    </Section>
  );

  const content = stats && (
    <div style={{
      display: "flex",
      flexDirection: "column",
      gap: 22,
      alignItems: "stretch",
    }}>
      {randomSection}
      {registeredSection}
      {messagesSection}
      {platformsSection}
    </div>
  );

  const header = (
    <div style={{ display: "flex", alignItems: "center", gap: 12 }}>
      {wide && <div style={{ fontSize: 18, fontWeight: 800, color: TEXT }}>stats</div>}
      <div style={{ marginLeft: "auto" }}>
        <LinkButton onClick={load} disabled={loading}>
          {loading ? "Оновлення..." : "Оновити"}
        </LinkButton>
      </div>
    </div>
  );

  if (wide) {
    return (
      <div style={{
        flex: 1, minHeight: 0, overflowY: "auto",
        padding: "22px 28px 28px",
        display: "flex", flexDirection: "column", gap: 18,
      }}>
        {header}
        {error && (
          <div style={{ fontSize: 12, fontWeight: 700, color: PINK, textAlign: "center" }}>{error}</div>
        )}
        {content}
      </div>
    );
  }

  return (
    <div style={{ display: "flex", flexDirection: "column", gap: 14, paddingTop: 8 }}>
      {header}
      {error && (
        <div style={{ fontSize: 12, fontWeight: 700, color: PINK, textAlign: "center" }}>{error}</div>
      )}
      {content}
    </div>
  );
}
