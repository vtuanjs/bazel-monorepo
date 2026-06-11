import { createNavigation } from "next-intl/navigation";

export const locales = ["en", "vi"] as const;
export const defaultLocale = "vi";

// Locale-aware navigation helpers. Import these instead of next/navigation so
// links and pushes keep the active locale prefix.
//
// `createNavigation` is next-intl's supported (non-deprecated) API; the older
// `createSharedPathnamesNavigation` produced a `Link` that resolved to
// `undefined` during static prerendering under React 19.
export const { Link, redirect, usePathname, useRouter, getPathname } = createNavigation({
  locales,
  defaultLocale,
  localePrefix: "as-needed",
});
