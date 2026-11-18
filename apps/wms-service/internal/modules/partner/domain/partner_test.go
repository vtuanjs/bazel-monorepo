package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestPartner_Update(t *testing.T) {
	t.Parallel()

	t.Run("return partner with the editable fields replaced when updated", func(t *testing.T) {
		phone, email, addr, tax, remark := "0901", "a@b.c", "1 Le Loi", "TAX-1", "vip"
		p := &Partner{ID: "p-1", Code: "PTN-1", Name: "Old", PartnerType: PartnerTypeCustomer, CreatedByID: "creator"}

		p.Update(UpdatePartnerInput{
			Name:        "New",
			PartnerType: PartnerTypeBoth,
			Phone:       &phone,
			Email:       &email,
			Address:     &addr,
			TaxCode:     &tax,
			Remark:      &remark,
		})

		assert.Equal(t, "New", p.Name)
		assert.Equal(t, PartnerTypeBoth, p.PartnerType)
		assert.Equal(t, &phone, p.Phone)
		assert.Equal(t, &email, p.Email)
		assert.Equal(t, &addr, p.Address)
		assert.Equal(t, &tax, p.TaxCode)
		assert.Equal(t, &remark, p.Remark)
		assert.Equal(t, "PTN-1", p.Code)
		assert.Equal(t, "creator", p.CreatedByID)
		assert.Empty(t, p.UpdatedByID)
	})
}

func TestPartner_SoftDelete(t *testing.T) {
	t.Parallel()

	t.Run("return partner marked deleted when soft deleted", func(t *testing.T) {
		p := &Partner{ID: "p-1"}

		p.SoftDelete()

		assert.WithinDuration(t, time.Now(), *p.DeletedAt, time.Second)
		assert.Empty(t, p.UpdatedByID)
	})
}

func TestPartner_MarkUpdated(t *testing.T) {
	t.Parallel()

	t.Run("record actor and stamp updated_at in UTC without touching version", func(t *testing.T) {
		x := Partner{Version: 3}
		x.MarkUpdated("actor-1")
		assert.Equal(t, "actor-1", x.UpdatedByID)
		assert.WithinDuration(t, time.Now(), x.UpdatedAt, time.Second)
		assert.Equal(t, time.UTC, x.UpdatedAt.Location())
		assert.Equal(t, int32(3), x.Version)
	})
}
