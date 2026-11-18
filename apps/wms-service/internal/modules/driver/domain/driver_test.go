package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestDriver_Update(t *testing.T) {
	t.Parallel()

	t.Run("return driver with editable fields replaced and phone kept when updated", func(t *testing.T) {
		issued := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
		expiry := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
		lt, bank, status := LicenseTypeC, BankName("VIB"), StatusDeactivate
		emergency, acctNo, acctName, branch := "0909", "123", "AN", "HCM"
		addr := &Address{Street: "Le Loi"}
		d := &Driver{ID: "d-1", Code: "DRV-1", Phone: "0901", Status: StatusActivated}

		d.Update(UpdateDriverInput{
			Name: "An", Email: "an@x.vn", IDCardNo: "ID-1", IDCardIssuedDate: issued,
			IDCardIssuedPlace: "HCM", Address: addr, LicenseNo: "LIC-1", LicenseExpiryDate: expiry,
			LicenseType: &lt, EmergencyContactPhone: &emergency, BankName: &bank,
			BankAccountNumber: &acctNo, BankAccountName: &acctName, BankBranchName: &branch,
			Status: &status,
		})

		assert.Equal(t, "An", d.Name)
		assert.Equal(t, "an@x.vn", d.Email)
		assert.Equal(t, "ID-1", d.IDCardNo)
		assert.Equal(t, issued, d.IDCardIssuedDate)
		assert.Equal(t, "HCM", d.IDCardIssuedPlace)
		assert.Equal(t, addr, d.Address)
		assert.Equal(t, "LIC-1", d.LicenseNo)
		assert.Equal(t, expiry, d.LicenseExpiryDate)
		assert.Equal(t, &lt, d.LicenseType)
		assert.Equal(t, &emergency, d.EmergencyContactPhone)
		assert.Equal(t, &bank, d.BankName)
		assert.Equal(t, &acctNo, d.BankAccountNumber)
		assert.Equal(t, &acctName, d.BankAccountName)
		assert.Equal(t, &branch, d.BankBranchName)
		assert.Equal(t, StatusDeactivate, d.Status)
		assert.Equal(t, "0901", d.Phone)
		assert.Equal(t, "DRV-1", d.Code)
		assert.Nil(t, d.UpdatedByID)
	})

	t.Run("return driver with its status unchanged when the update omits it", func(t *testing.T) {
		d := &Driver{Status: StatusDeactivate}

		d.Update(UpdateDriverInput{Name: "An"})

		assert.Equal(t, StatusDeactivate, d.Status)
	})
}

func TestDriver_UpdateProfile(t *testing.T) {
	t.Parallel()

	t.Run("return driver with e-mail and avatar replaced when both are supplied", func(t *testing.T) {
		avatar := &Attachment{URL: "https://cdn/a.png"}
		d := &Driver{Name: "An", Email: "old@x.vn"}

		d.UpdateProfile(MobileUpdateDriverInput{Email: "new@x.vn", Avatar: avatar})

		assert.Equal(t, "new@x.vn", d.Email)
		assert.Equal(t, avatar, d.Avatar)
		assert.Equal(t, "An", d.Name)
		assert.Nil(t, d.UpdatedByID)
	})

	t.Run("return driver with e-mail and avatar kept when both are omitted", func(t *testing.T) {
		avatar := &Attachment{URL: "https://cdn/a.png"}
		d := &Driver{Email: "old@x.vn", Avatar: avatar}

		d.UpdateProfile(MobileUpdateDriverInput{})

		assert.Equal(t, "old@x.vn", d.Email)
		assert.Equal(t, avatar, d.Avatar)
		assert.Nil(t, d.UpdatedByID)
	})
}

func TestDriver_SoftDelete(t *testing.T) {
	t.Parallel()

	t.Run("return driver marked deleted when soft deleted", func(t *testing.T) {
		d := &Driver{ID: "d-1"}

		d.SoftDelete()

		assert.WithinDuration(t, time.Now(), *d.DeletedAt, time.Second)
		assert.Nil(t, d.UpdatedByID)
	})
}

func TestDriver_MarkUpdated(t *testing.T) {
	t.Parallel()

	t.Run("record actor and stamp updated_at in UTC without touching version", func(t *testing.T) {
		x := Driver{Version: 3}
		x.MarkUpdated("actor-1")
		if assert.NotNil(t, x.UpdatedByID) {
			assert.Equal(t, "actor-1", *x.UpdatedByID)
		}
		assert.WithinDuration(t, time.Now(), x.UpdatedAt, time.Second)
		assert.Equal(t, time.UTC, x.UpdatedAt.Location())
		assert.Equal(t, int32(3), x.Version)
	})
}
