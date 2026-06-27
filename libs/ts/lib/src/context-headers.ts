import type { Interceptor } from "@connectrpc/connect";

const DEFAULT_LOCALE = "en";

/**
 * uuidv7 generates an RFC 9562 version-7 UUID: a 48-bit Unix-millisecond
 * timestamp prefix (time-ordered, index-friendly) followed by random bits.
 * Used for the X-Request-Id header so requests are traceable and sortable.
 */
export function uuidv7(): string {
  const bytes = new Uint8Array(16);
  crypto.getRandomValues(bytes);

  // First 48 bits: big-endian Unix timestamp in milliseconds.
  const ms = Date.now();
  bytes[0] = (ms / 2 ** 40) & 0xff;
  bytes[1] = (ms / 2 ** 32) & 0xff;
  bytes[2] = (ms / 2 ** 24) & 0xff;
  bytes[3] = (ms / 2 ** 16) & 0xff;
  bytes[4] = (ms / 2 ** 8) & 0xff;
  bytes[5] = ms & 0xff;

  // Version 7 in the high nibble of byte 6; variant 10xx in byte 8.
  bytes[6] = (bytes[6]! & 0x0f) | 0x70;
  bytes[8] = (bytes[8]! & 0x3f) | 0x80;

  const hex = Array.from(bytes, (b) => b.toString(16).padStart(2, "0"));
  return `${hex.slice(0, 4).join("")}-${hex.slice(4, 6).join("")}-${hex
    .slice(6, 8)
    .join("")}-${hex.slice(8, 10).join("")}-${hex.slice(10, 16).join("")}`;
}

// currentLocale reads the active locale from the URL's first path segment
// (next-intl routes as /en/..., /vi/...), falling back to "en".
function currentLocale(): string {
  if (typeof window === "undefined") return DEFAULT_LOCALE;
  const segment = window.location.pathname.split("/")[1] ?? "";
  return /^[a-z]{2}$/i.test(segment) ? segment : DEFAULT_LOCALE;
}

// currentTimezoneOffset returns the browser's UTC offset in hours as a string
// (e.g. "9" for UTC+9, "-4" for UTC-4, "4.5" for UTC+4:30). getTimezoneOffset
// is minutes *behind* UTC, so the sign is inverted. Fractional zones keep their
// half/quarter-hour precision — no rounding.
function currentTimezoneOffset(): string {
  return String(-new Date().getTimezoneOffset() / 60);
}

/**
 * contextInterceptor attaches per-request context headers to every outgoing
 * Connect call: X-Locale (active UI locale), X-Tz (browser UTC offset in hours),
 * and X-Request-Id (a fresh uuidv7 for tracing).
 */
export const contextInterceptor: Interceptor = (next) => (req) => {
  req.header.set("X-Locale", currentLocale());
  req.header.set("X-Tz", currentTimezoneOffset());
  if (!req.header.has("X-Request-Id")) {
    req.header.set("X-Request-Id", uuidv7());
  }
  return next(req);
};
