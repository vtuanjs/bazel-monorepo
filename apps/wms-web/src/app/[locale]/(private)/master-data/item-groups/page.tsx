"use client";

import { PlusOutlined } from "@ant-design/icons";
import type { ProductGroup } from "@vtuanjsorg/api-client";
import { BaseTable, EntityFormModal, PageCard, buildActionColumn } from "@vtuanjsorg/components";
import type { FieldDef } from "@vtuanjsorg/components";
import { Button } from "antd";
import type { ColumnsType } from "antd/es/table";
import { useTranslations } from "next-intl";

import { useFormModal, usePageMeta } from "@/hooks";

import { useItemGroups, type ItemGroupFormValues } from "./_logic/useItemGroups";

const fields: FieldDef[] = [
  { name: "name", label: "Name", required: true },
  { name: "remark", label: "Remark", type: "textarea" },
];

export default function ItemGroupsPage() {
  const t = useTranslations("Nav");
  usePageMeta("item-groups", [{ title: t("MasterData") }, { title: t("ItemGroups") }]);

  const {
    groups, total, page, pageSize, setPage, setPageSize,
    isLoading, createGroup, updateGroup, deleteGroup,
    isCreating, isUpdating,
  } = useItemGroups();

  const modal = useFormModal<ItemGroupFormValues, ProductGroup>({
    onSubmit: async (values, editing) => {
      if (editing) {
        await updateGroup(editing.id, values);
      } else {
        await createGroup(values);
      }
    },
    getInitialValues: (group) => ({
      name: group.name,
      remark: group.remark,
    }),
  });

  const actionColumn = buildActionColumn<ProductGroup>({
    labels: { title: "Actions", edit: "Edit", delete: "Delete" },
    onEdit: modal.openEdit,
    onDelete: (group) => deleteGroup(group.id),
    deleteConfirm: { title: "Delete item group?", okText: "Delete", cancelText: "Cancel" },
  });

  const columns: ColumnsType<ProductGroup> = [
    { title: "Code", dataIndex: "code", key: "code" },
    { title: "Name", dataIndex: "name", key: "name" },
    { title: "Remark", dataIndex: "remark", key: "remark" },
    actionColumn,
  ];

  return (
    <>
      <PageCard
        data-testid="item-groups-page"
        title={t("ItemGroups")}
        action={
          <Button
            type="primary"
            icon={<PlusOutlined />}
            onClick={modal.openCreate}
            data-testid="item-groups-page-create"
          >
            Create Item Group
          </Button>
        }
      >
        <BaseTable<ProductGroup>
          rowKey="id"
          columns={columns}
          dataSource={groups}
          loading={isLoading}
          data-testid="item-groups-page-table"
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
        title={modal.isEdit ? "Edit Item Group" : "Create Item Group"}
        form={modal.form}
        fields={fields}
        onOk={modal.handleOk}
        onCancel={modal.close}
        afterOpenChange={modal.afterOpenChange}
        okText="Save"
        cancelText="Cancel"
        confirmLoading={modal.isEdit ? isUpdating : isCreating}
        data-testid="item-groups-page-modal"
      />
    </>
  );
}
