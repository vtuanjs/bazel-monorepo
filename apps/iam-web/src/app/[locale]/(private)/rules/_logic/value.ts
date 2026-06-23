import { fromJson, fromJsonString, toJson, toJsonString } from "@bufbuild/protobuf";
import type { JsonObject, JsonValue } from "@bufbuild/protobuf";
import { ValueSchema } from "@bufbuild/protobuf/wkt";
import type { Value } from "@bufbuild/protobuf/wkt";

/** Wrap a plain JS value (number/string/bool/array/object) as a protobuf Value. */
export function jsToValue(v: JsonValue): Value {
  return fromJson(ValueSchema, v);
}

/** Unwrap a protobuf Value to a plain JS value (undefined when unset). */
export function valueToJs(v?: Value): JsonValue | undefined {
  if (!v) return undefined;
  return toJson(ValueSchema, v);
}

/**
 * Helpers to bridge the rule engine's `google.protobuf.Value` / `Struct` fields
 * (used for default outputs, rule outputs, and evaluation facts) to/from the
 * JSON text the forms edit. All throwing parsers surface a single friendly
 * "invalid JSON" message via the form validator.
 */

/** Render a protobuf Value as compact JSON text (empty string when unset). */
export function valueToText(value?: Value): string {
  if (!value) return "";
  return toJsonString(ValueSchema, value);
}

/** Render a protobuf Value as pretty JSON for read-only display. */
export function valueToPretty(value?: Value): string {
  if (!value) return "-";
  return toJsonString(ValueSchema, value, { prettySpaces: 2 });
}

/** Parse JSON text into a Value, or `undefined` when blank. Throws on bad JSON. */
export function parseValueText(text: string): Value | undefined {
  const trimmed = text.trim();
  if (!trimmed) return undefined;
  return fromJsonString(ValueSchema, trimmed);
}

/**
 * Parse a JSON object into a plain object (used for evaluation facts — the
 * `google.protobuf.Struct` field is represented as a JsonObject). Throws when
 * the text is not a JSON object.
 */
export function parseFactsText(text: string): JsonObject {
  const trimmed = text.trim();
  if (!trimmed) return {};
  const parsed: unknown = JSON.parse(trimmed);
  if (parsed === null || typeof parsed !== "object" || Array.isArray(parsed)) {
    throw new Error("facts must be a JSON object");
  }
  return parsed as JsonObject;
}

/** True when the text is blank or parseable as a JSON Value. */
export function isValidValueText(text: string): boolean {
  try {
    parseValueText(text);
    return true;
  } catch {
    return false;
  }
}

/** True when the text is blank or parseable as a JSON object (facts). */
export function isValidStructText(text: string): boolean {
  try {
    parseFactsText(text);
    return true;
  } catch {
    return false;
  }
}
