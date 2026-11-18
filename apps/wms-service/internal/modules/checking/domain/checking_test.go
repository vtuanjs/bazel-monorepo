package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestCreate(t *testing.T) {
	t.Parallel()

	t.Run("return draft checking with actor and fields set when created", func(t *testing.T) {
		at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
		in := CreateCheckingInput{
			OrgID: "org-1", VehiclePlate: "51C-1", DriverName: "An", DriverPhone: "0901",
			DriverIDNo: "ID-1", ScheduledAt: &at, Remark: "late",
		}

		got := Create(in, "CHK-1", "actor-1")

		assert.NotEmpty(t, got.ID)
		assert.Equal(t, "org-1", got.OrgID)
		assert.Equal(t, "CHK-1", got.Code)
		assert.Equal(t, StatusDraft, got.Status)
		assert.Equal(t, "actor-1", got.CreatedByID)
		assert.Equal(t, "actor-1", got.UpdatedByID)
		assert.Equal(t, "51C-1", *got.VehiclePlate)
		assert.Equal(t, "An", *got.DriverName)
		assert.Equal(t, "0901", *got.DriverPhone)
		assert.Equal(t, "ID-1", *got.DriverIDNo)
		assert.Equal(t, &at, got.ScheduledAt)
		assert.Equal(t, "late", *got.Remark)
	})

	t.Run("return nil optional fields when inputs are empty", func(t *testing.T) {
		got := Create(CreateCheckingInput{OrgID: "org-1"}, "CHK-2", "actor-1")

		assert.Nil(t, got.VehiclePlate)
		assert.Nil(t, got.DriverName)
		assert.Nil(t, got.DriverPhone)
		assert.Nil(t, got.DriverIDNo)
		assert.Nil(t, got.Remark)
	})
}

func TestRegisterDriver(t *testing.T) {
	t.Parallel()

	t.Run("return draft checking without actor or remark when a driver self-registers", func(t *testing.T) {
		at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
		in := RegisterDriverInput{
			OrgID: "org-1", VehiclePlate: "51C-1", DriverName: "An", DriverPhone: "0901",
			DriverIDNo: "ID-1", ScheduledAt: &at,
		}

		got := RegisterDriver(in, "CHK-1")

		assert.NotEmpty(t, got.ID)
		assert.Equal(t, "org-1", got.OrgID)
		assert.Equal(t, "CHK-1", got.Code)
		assert.Equal(t, StatusDraft, got.Status)
		assert.Empty(t, got.CreatedByID)
		assert.Empty(t, got.UpdatedByID)
		assert.Equal(t, "51C-1", *got.VehiclePlate)
		assert.Equal(t, "An", *got.DriverName)
		assert.Equal(t, "0901", *got.DriverPhone)
		assert.Equal(t, "ID-1", *got.DriverIDNo)
		assert.Equal(t, &at, got.ScheduledAt)
		assert.Nil(t, got.Remark)
	})
}

func TestChecking_Update(t *testing.T) {
	t.Parallel()

	t.Run("return checking with status and editable fields replaced when updated", func(t *testing.T) {
		scheduled := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
		checked := scheduled.Add(time.Hour)
		ch := &Checking{ID: "c-1", Code: "CHK-1", Status: StatusDraft, CreatedByID: "creator"}

		ch.Update(UpdateCheckingInput{
			Status: StatusApproved, VehiclePlate: "51C-1", DriverName: "An", DriverPhone: "0901",
			DriverIDNo: "ID-1", ScheduledAt: &scheduled, CheckedAt: &checked, Remark: "ok",
		})

		assert.Equal(t, StatusApproved, ch.Status)
		assert.Equal(t, "51C-1", *ch.VehiclePlate)
		assert.Equal(t, "An", *ch.DriverName)
		assert.Equal(t, "0901", *ch.DriverPhone)
		assert.Equal(t, "ID-1", *ch.DriverIDNo)
		assert.Equal(t, &scheduled, ch.ScheduledAt)
		assert.Equal(t, &checked, ch.CheckedAt)
		assert.Equal(t, "ok", *ch.Remark)
		assert.Equal(t, "CHK-1", ch.Code)
		assert.Equal(t, "creator", ch.CreatedByID)
		assert.Empty(t, ch.UpdatedByID)
	})

	t.Run("return cleared optional fields when inputs are empty", func(t *testing.T) {
		plate := "51C-1"
		ch := &Checking{VehiclePlate: &plate}

		ch.Update(UpdateCheckingInput{Status: StatusChecking})

		assert.Nil(t, ch.VehiclePlate)
		assert.Nil(t, ch.Remark)
	})
}

func TestChecking_SoftDelete(t *testing.T) {
	t.Parallel()

	t.Run("return checking marked deleted when soft deleted", func(t *testing.T) {
		ch := &Checking{ID: "c-1"}

		ch.SoftDelete()

		assert.WithinDuration(t, time.Now(), *ch.DeletedAt, time.Second)
		assert.Empty(t, ch.UpdatedByID)
	})
}

func TestChecking_MarkUpdated(t *testing.T) {
	t.Parallel()

	t.Run("record actor and stamp updated_at in UTC without touching version", func(t *testing.T) {
		x := Checking{Version: 3}
		x.MarkUpdated("actor-1")
		assert.Equal(t, "actor-1", x.UpdatedByID)
		assert.WithinDuration(t, time.Now(), x.UpdatedAt, time.Second)
		assert.Equal(t, time.UTC, x.UpdatedAt.Location())
		assert.Equal(t, int32(3), x.Version)
	})
}
