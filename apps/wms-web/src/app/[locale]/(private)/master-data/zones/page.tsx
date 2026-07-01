"use client";

import { PlusOutlined } from "@ant-design/icons";
import type { WarehouseZone } from "@vtuanjsorg/api-client";
import { BaseTable, EntityFormModal, PageCard, buildActionColumn } from "@vtuanjsorg/components";
import type { FieldDef } from "@vtuanjsorg/components";
import { Button } from "antd";
import type { ColumnsType } from "antd/es/table";
import { useTranslations } from "next-intl";

import { useFormModal, usePageMeta } from "@/hooks";

import { useZones, type ZoneFormValues } from "./_logic/useZones";

const fields: FieldDef[] = [
  { name: "name", label: "Name", required: true },
  { name: "totalRows", label: "Rows", type: "number", required: true },
  { name: "totalColumns", label: "Columns", type: "number", required: true },
  { name: "totalLevels", label: "Levels", type: "number", required: true },
  { name: "remark", label: "Remark", type: "textarea" },
];

export default function ZonesPage() {
  const t = useTranslations("Nav");
  usePageMeta("zones", [{ title: t("MasterData") }, { title: t("Zones") }]);

  const {
    zones, total, page, pageSize, setPage, setPageSize,
    isLoading, createZone, updateZone, deleteZone, isCreating, isUpdating,
  } = useZones();

  const modal = useFormModal<ZoneFormValues, WarehouseZone>({
    onSubmit: async (values, editing) => {
      if (editing) {
        await updateZone(editing.id, values);
      } else {
        await createZone(values);
      }
    },
    getInitialValues: (zone) => ({
      name: zone.name,
      remark: zone.remark,
      totalRows: zone.totalRows,
      totalColumns: zone.totalColumns,
      totalLevels: zone.totalLevels,
    }),
  });

  const actionColumn = buildActionColumn<WarehouseZone>({
    labels: { title: "Actions", edit: "Edit", delete: "Delete" },
    onEdit: modal.openEdit,
    onDelete: (zone) => deleteZone(zone.id),
    deleteConfirm: { title: "Delete zone?", okText: "Delete", cancelText: "Cancel" },
  });

  const columns: ColumnsType<WarehouseZone> = [
    { title: "Code", dataIndex: "code", key: "code" },
    { title: "Name", dataIndex: "name", key: "name" },
    { title: "Rows", dataIndex: "totalRows", key: "totalRows" },
    { title: "Columns", dataIndex: "totalColumns", key: "totalColumns" },
    { title: "Levels", dataIndex: "totalLevels", key: "totalLevels" },
    { title: "Remark", dataIndex: "remark", key: "remark" },
    actionColumn,
  ];

  return (
    <>
      <PageCard
        data-testid="zones-page"
        title={t("Zones")}
        action={
          <Button
            type="primary"
            icon={<PlusOutlined />}
            onClick={modal.openCreate}
            data-testid="zones-page-create"
          >
            Create Zone
          </Button>
        }
      >
        <BaseTable<WarehouseZone>
          rowKey="id"
          columns={columns}
          dataSource={zones}
          loading={isLoading}
          data-testid="zones-page-table"
          pagination={{
            current: page,
            pageSize,
            total,
            onChange: (p, ps) => { setPage(p); setPageSize(ps); },
            showSizeChanger: true,
            showTotal: (count) => `${count}`,
          }}
        />
      </PageCard>

      <EntityFormModal
        open={modal.open}
        title={modal.isEdit ? "Edit Zone" : "Create Zone"}
        form={modal.form}
        fields={fields}
        onOk={modal.handleOk}
        onCancel={modal.close}
        afterOpenChange={modal.afterOpenChange}
        okText="Save"
        cancelText="Cancel"
        confirmLoading={modal.isEdit ? isUpdating : isCreating}
        data-testid="zones-page-modal"
      />
    </>
  );
}
