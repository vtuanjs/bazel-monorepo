"use client";

import { DeleteOutlined, PlusOutlined } from "@ant-design/icons";
import type { RuleLabelFieldMessage } from "@vtuanjsorg/api-client";
import {
  Button,
  Empty,
  Flex,
  Input,
  InputNumber,
  Segmented,
  Select,
  Space,
} from "antd";
import { useTranslations } from "next-intl";

import { testIds } from "@/testIds";

import { isListOperator, type SelectOption } from "../_logic/fieldTypes";
import { valueToJs } from "../_logic/value";

/** A clause's editable value: a scalar, or a string list for in/not_in. */
export type ClauseValue = string | number | boolean | string[] | undefined;

/** One builder clause; value is a plain JS primitive or string[] for list ops. */
export interface ClauseForm {
  field: string;
  op: string;
  value: ClauseValue;
}

export interface ClauseBuilderValue {
  logic: string;
  clauses: ClauseForm[];
}

interface ClauseBuilderProps {
  /** Controlled value (AntD Form injects value/onChange). */
  value?: ClauseBuilderValue;
  onChange?: (value: ClauseBuilderValue) => void;
  fields: RuleLabelFieldMessage[];
  operatorsByType: Record<string, string[]>;
}

const EMPTY: ClauseBuilderValue = { logic: "AND", clauses: [] };

function fieldOptions(field?: RuleLabelFieldMessage): SelectOption[] {
  if (!field || field.fieldType !== "SELECT") return [];
  return (valueToJs(field.options) as SelectOption[] | undefined) ?? [];
}

/**
 * ClauseBuilder renders the typed condition builder: an AND/OR selector plus a
 * row per clause (field → operator → typed value). Operators come from the
 * server's per-type map; the value input adapts to the field type and operator.
 */
export function ClauseBuilder({
  value,
  onChange,
  fields,
  operatorsByType,
}: ClauseBuilderProps) {
  const tRules = useTranslations("Rules");
  const current = value ?? EMPTY;
  const byKey = new Map(fields.map((f) => [f.key, f]));

  const emit = (next: ClauseBuilderValue) => onChange?.(next);

  const setLogic = (logic: string) => emit({ ...current, logic });

  const patchClause = (idx: number, patch: Partial<ClauseForm>) => {
    const clauses = current.clauses.map((c, i) =>
      i === idx ? { ...c, ...patch } : c,
    );
    emit({ ...current, clauses });
  };

  const addClause = () => {
    const first = fields[0];
    const ops = first ? operatorsByType[first.fieldType] ?? [] : [];
    emit({
      ...current,
      clauses: [
        ...current.clauses,
        { field: first?.key ?? "", op: ops[0] ?? "=", value: undefined },
      ],
    });
  };

  const removeClause = (idx: number) => {
    emit({ ...current, clauses: current.clauses.filter((_, i) => i !== idx) });
  };

  const onFieldChange = (idx: number, key: string) => {
    const f = byKey.get(key);
    const ops = f ? operatorsByType[f.fieldType] ?? [] : [];
    patchClause(idx, { field: key, op: ops[0] ?? "=", value: undefined });
  };

  const onOpChange = (idx: number, op: string) => {
    const prev = current.clauses[idx];
    // Reset the value when switching between list and scalar operators.
    const wasList = prev ? isListOperator(prev.op) : false;
    const resetValue = wasList !== isListOperator(op);
    patchClause(idx, { op, ...(resetValue ? { value: undefined } : {}) });
  };

  if (fields.length === 0) {
    return <Empty description={tRules("NoFields")} />;
  }

  return (
    <Space direction="vertical" size="middle" style={{ width: "100%" }}>
      <Segmented
        value={current.logic}
        onChange={(v) => setLogic(String(v))}
        options={[
          { label: tRules("MatchAll"), value: "AND" },
          { label: tRules("MatchAny"), value: "OR" },
        ]}
      />

      {current.clauses.map((clause, idx) => {
        const field = byKey.get(clause.field);
        const ops = field ? operatorsByType[field.fieldType] ?? [] : [];
        return (
          <Flex key={idx} gap="small" align="start" data-testid={testIds.clauseRow}>
            <Select
              style={{ width: 180, flexShrink: 0 }}
              value={clause.field || undefined}
              onChange={(v) => onFieldChange(idx, v)}
              placeholder={tRules("ClauseField")}
              options={fields.map((f) => ({ value: f.key, label: f.key }))}
            />
            <Select
              style={{ width: 140, flexShrink: 0 }}
              value={clause.op}
              onChange={(v) => onOpChange(idx, v)}
              options={ops.map((op) => ({ value: op, label: op }))}
            />
            <div style={{ flex: 1, minWidth: 0 }}>
              <ClauseValueInput
                field={field}
                op={clause.op}
                value={clause.value}
                onChange={(v) => patchClause(idx, { value: v })}
              />
            </div>
            <Button
              type="text"
              danger
              icon={<DeleteOutlined />}
              onClick={() => removeClause(idx)}
              data-testid={testIds.clauseRemove}
            />
          </Flex>
        );
      })}

      <Button
        type="dashed"
        icon={<PlusOutlined />}
        onClick={addClause}
        data-testid={testIds.clauseAdd}
        block
      >
        {tRules("AddClause")}
      </Button>
    </Space>
  );
}

interface ClauseValueInputProps {
  field?: RuleLabelFieldMessage;
  op: string;
  value: ClauseValue;
  onChange: (value: ClauseValue) => void;
}

/** ClauseValueInput renders the value control appropriate to field type + op. */
function ClauseValueInput({ field, op, value, onChange }: ClauseValueInputProps) {
  const tRules = useTranslations("Rules");
  const placeholder = tRules("ClauseValue");

  if (!field) {
    return <Input value={value as string} onChange={(e) => onChange(e.target.value)} disabled />;
  }

  const list = isListOperator(op);

  if (field.fieldType === "NUMBER") {
    return (
      <InputNumber
        style={{ width: "100%" }}
        value={value as number}
        onChange={(v) => onChange(v ?? undefined)}
        placeholder={placeholder}
      />
    );
  }

  if (field.fieldType === "BOOL") {
    return (
      <Select
        style={{ width: "100%" }}
        value={value as boolean}
        onChange={(v) => onChange(v)}
        options={[
          { value: true, label: "true" },
          { value: false, label: "false" },
        ]}
      />
    );
  }

  if (field.fieldType === "SELECT") {
    const opts = fieldOptions(field).map((o) => ({
      value: o.value,
      label: o.value,
    }));
    return (
      <Select
        style={{ width: "100%" }}
        mode={list ? "multiple" : undefined}
        value={value as string | string[]}
        onChange={(v) => onChange(v)}
        options={opts}
        placeholder={placeholder}
      />
    );
  }

  // STRING: free text, or a tag list for in/not_in.
  if (list) {
    return (
      <Select
        style={{ width: "100%" }}
        mode="tags"
        value={(value as string[]) ?? []}
        onChange={(v) => onChange(v)}
        placeholder={placeholder}
        tokenSeparators={[","]}
      />
    );
  }
  return (
    <Input
      value={value as string}
      onChange={(e) => onChange(e.target.value)}
      placeholder={placeholder}
    />
  );
}
