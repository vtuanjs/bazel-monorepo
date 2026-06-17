import type { MessageKeys, NestedKeyOf } from "next-intl";

type IntlMessageKey = MessageKeys<IntlMessages, NestedKeyOf<IntlMessages>>;

export type AppTranslations = (key: IntlMessageKey) => string;
