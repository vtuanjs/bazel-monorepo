import { getRequestConfig } from "next-intl/server";

export const locales = ["en", "vi"] as const;
export const defaultLocale = "vi";

export default getRequestConfig(async ({ requestLocale }) => {
  // next-intl 3.22+: resolve the active locale from the request and fall back
  // to the default when it is missing or unconfigured. Returning `locale` is
  // required for static rendering to work.
  const requested = await requestLocale;
  const locale = locales.includes(requested as (typeof locales)[number])
    ? (requested as (typeof locales)[number])
    : defaultLocale;

  const messages = (await import(`../locales/${locale}.json`)).default;

  return {
    locale,
    messages,
    // Be permissive about missing keys so feature tasks can use descriptive
    // t("...") keys without first registering them in the locale JSON.
    onError(error) {
      if (error.code === "MISSING_MESSAGE") {
        return;
      }
      // Surface every other kind of error during development.
      console.error(error);
    },
    getMessageFallback({ key }) {
      // Return the last path segment so the UI shows something human-readable.
      const segments = key.split(".");
      return segments[segments.length - 1] ?? key;
    },
  };
});
