"use client";

import { StatusTag } from "@vtuanjsorg/ui";
import { Tag } from "antd";
import type { ColumnsType } from "antd/es/table";
import { useTranslations } from "next-intl";

import { EntityListPage } from "@/components/common";
import type { FieldDef } from "@/components/common";
import { usePageMeta } from "@/hooks";
import { mockId, products, useEntityCrud } from "@/lib/mock";
import type { Product } from "@/lib/mock";

interface ProductForm {
  code: string;
  name: string;
  sku: string;
  barcode?: string;
  type: Product["type"];
  group?: string;
  uom?: string;
  storageType: Product["storageType"];
  customer?: string;
  isUsed?: boolean;
}

const fields: FieldDef[] = [
  { name: "code", label: "Code", required: true },
  { name: "name", label: "Name", required: true },
  { name: "sku", label: "SKU", required: true },
  { name: "barcode", label: "Barcode" },
  { name: "type", label: "Type", type: "select", required: true, options: [
    { label: "Single", value: "SINGLE" },
    { label: "Combo", value: "COMBO" },
  ] },
  { name: "group", label: "Group" },
  { name: "uom", label: "UoM" },
  { name: "storageType", label: "Storage Type", type: "select", options: [
    { label: "Normal", value: "NORMAL" },
    { label: "Air Condition", value: "AIR_CONDITION" },
  ] },
  { name: "customer", label: "Customer" },
  { name: "isUsed", label: "In Use", type: "switch" },
];

export default function ItemsPage() {
  const t = useTranslations("Nav");
  usePageMeta("items", [{ title: t("MasterData") }, { title: t("Items") }]);

  const crud = useEntityCrud<Product, ProductForm>({
    seed: products,
    fields,
    matches: (row, q) =>
      [row.code, row.name, row.sku, row.barcode].some((v) => v.toLowerCase().includes(q)),
    toValues: (row) => row,
    fromValues: (values, editing) => ({
      id: editing?.id ?? mockId("p"),
      code: values.code,
      name: values.name,
      sku: values.sku,
      barcode: values.barcode ?? "",
      type: values.type,
      group: values.group ?? "",
      uom: values.uom ?? "",
      storageType: values.storageType ?? "NORMAL",
      customer: values.customer ?? "",
      isUsed: values.isUsed ?? false,
    }),
  });

  const columns: ColumnsType<Product> = [
    { title: "Code", dataIndex: "code", key: "code" },
    { title: "Name", dataIndex: "name", key: "name" },
    { title: "SKU", dataIndex: "sku", key: "sku" },
    { title: "Type", dataIndex: "type", key: "type", render: (v: Product["type"]) => <Tag color={v === "COMBO" ? "purple" : "blue"}>{v}</Tag> },
    { title: "Group", dataIndex: "group", key: "group" },
    { title: "UoM", dataIndex: "uom", key: "uom" },
    { title: "Storage", dataIndex: "storageType", key: "storageType" },
    { title: "Customer", dataIndex: "customer", key: "customer" },
    { title: "In Use", dataIndex: "isUsed", key: "isUsed", render: (v: boolean) => <StatusTag tone={v ? "success" : "default"}>{v ? "Yes" : "No"}</StatusTag> },
  ];

  return (
    <EntityListPage<Product>
      testId="items-page"
      title={t("Items")}
      entityName="Item"
      columns={columns}
      crud={crud}
      searchPlaceholder="Search by code, name, SKU, barcode"
    />
  );
}
