// Strongly-typed message catalog derived from the English locale file so
// useTranslations() keys are checked at the type level.
type Messages = typeof import("./locales/en.json");

declare interface IntlMessages extends Messages {}
