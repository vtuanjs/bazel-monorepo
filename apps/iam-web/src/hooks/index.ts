// Shared, app-agnostic hooks come from @vtuanjsorg/hooks; usePageMeta is bound
// to this app's Common context; useFreshOverrides is app-specific (it depends on
// an app-local highlight style).
export { useFormModal, useListPageState } from "@vtuanjsorg/hooks";
export { usePageMeta } from "@/lib/context";
export type { BreadcrumbItem } from "@vtuanjsorg/lib";
export { freshRowClassName, useFreshOverrides } from "./useFreshOverrides";
