// Reusable presentational components are shared via @vtuanjsorg/components;
// EntityListPage stays here because it is wired to this app's mock CRUD layer.
export {
  PageCard,
  BaseTable,
  FilterForm,
  buildActionColumn,
  EntityFormModal,
} from "@vtuanjsorg/components";
export type { PageCardProps, FieldDef, FieldOption } from "@vtuanjsorg/components";
export { EntityListPage } from "./EntityListPage";
