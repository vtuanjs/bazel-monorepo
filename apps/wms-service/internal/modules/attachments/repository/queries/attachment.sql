-- name: UpsertAttachment :one
INSERT INTO attachments (org_id, ref_id, ref_type, seq, url, name, file_type, size, created_by_id, updated_by_id)
VALUES (@org_id, @ref_id, @ref_type, @seq, @url, @name, @file_type, @size, @created_by_id, @updated_by_id)
ON CONFLICT (org_id, ref_id, ref_type, seq) DO UPDATE
  SET url = EXCLUDED.url,
      name = EXCLUDED.name,
      file_type = EXCLUDED.file_type,
      size = EXCLUDED.size,
      updated_by_id = EXCLUDED.updated_by_id,
      updated_at = NOW(),
      -- ReplaceAttachments soft-deletes the old rows first, so the conflicting
      -- row is usually a soft-deleted one being reused: revive it.
      deleted_at = NULL,
      version = attachments.version + 1
RETURNING *;

-- name: ListAttachmentsByRef :many
SELECT * FROM attachments
WHERE org_id = @org_id AND ref_id = @ref_id AND ref_type = @ref_type AND deleted_at IS NULL
ORDER BY seq ASC;

-- name: DeleteAttachmentsByRef :exec
UPDATE attachments SET deleted_at = NOW()
WHERE org_id = @org_id AND ref_id = @ref_id AND ref_type = @ref_type AND deleted_at IS NULL;
