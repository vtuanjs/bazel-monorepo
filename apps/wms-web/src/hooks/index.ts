// Shared, app-agnostic hooks come from @vtuanjsorg/hooks; usePageMeta is bound
// to this app's Common context (it sets breadcrumbs + selected menu).
export { useFormModal, useListPageState } from "@vtuanjsorg/hooks";
export { usePageMeta } from "@/lib/context";
export type { BreadcrumbItem } from "@vtuanjsorg/lib";
