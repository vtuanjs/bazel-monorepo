import createMiddleware from "next-intl/middleware";

export default createMiddleware({
  locales: ["en", "vi"],
  defaultLocale: "en",
  localePrefix: "as-needed",
});

export const config = {
  // Match all paths except API routes, Next.js internals and static files.
  matcher: ["/((?!api|_next|.*\\..*).*)"],
};
