/** Field types mirror the backend domain.FieldType source of truth. */
export const FIELD_TYPES = ["ORG", "NUMBER", "STRING", "BOOL", "SELECT"] as const;
export type FieldTypeId = (typeof FIELD_TYPES)[number];

/** One allowed choice for a SELECT field, persisted in the field's options. */
export interface SelectOption {
  value: string;
  label: string;
}


/** True when the operator takes a list value (in / not_in). */
export function isListOperator(op: string): boolean {
  return op === "in" || op === "not_in";
}
