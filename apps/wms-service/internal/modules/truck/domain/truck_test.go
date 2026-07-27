package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/vtuanjsorg/monorepo/libs/go/errs"
)

func TestEnums_Valid(t *testing.T) {
	t.Parallel()

	t.Run("accept every known truck type", func(t *testing.T) {
		for _, v := range []Type{
			TypeRefrigerated, TypeDryBox, TypeCanvasBody, TypeMezzanine, TypeLorryCrane,
			TypeCylinderLift, TypeDump, TypeTank, TypeTractor, TypeVan, TypeOtherTrucks,
		} {
			assert.True(t, v.Valid(), string(v))
		}
	})

	t.Run("reject an unknown truck type", func(t *testing.T) {
		assert.False(t, Type("SPACESHIP").Valid())
	})

	t.Run("accept every known trailer type", func(t *testing.T) {
		for _, v := range []TrailerType{
			TrailerSideKit, TrailerFlatbed, TrailerLowSideKit, TrailerLowBoy, TrailerTanker,
			TrailerContainer20, TrailerContainer40, TrailerDump, TrailerOther,
		} {
			assert.True(t, v.Valid(), string(v))
		}
	})

	t.Run("reject an unknown trailer type", func(t *testing.T) {
		assert.False(t, TrailerType("SLED").Valid())
	})

	t.Run("accept both truck statuses", func(t *testing.T) {
		assert.True(t, StatusActivated.Valid())
		assert.True(t, StatusDeactivate.Valid())
	})

	t.Run("reject an unknown status", func(t *testing.T) {
		assert.False(t, Status("PARKED").Valid())
	})

	t.Run("accept every known gps provider", func(t *testing.T) {
		for _, v := range []GPSProvider{
			GPSVietmap, GPSVEcom, GPSViettel, GPSAdsun, GPSEposi, GPSVietcom, GPSVietTech,
			GPSVnet, GPSBinhAn, GPSBinhMinh, GPSVietGlobal, GPSProtrack, GPSEup, GPSVns,
			GPSKhanhHoi, GPSITracking, GPSLika, GPSVnetGPS,
		} {
			assert.True(t, v.Valid(), string(v))
		}
	})

	t.Run("reject the legacy space-padded VIETMAP spelling", func(t *testing.T) {
		assert.False(t, GPSProvider("  VIETMAP").Valid())
	})
}

func TestGeneral_Validate(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 7, 27, 0, 0, 0, 0, time.UTC)
	past := now.AddDate(-1, 0, 0)
	future := now.AddDate(1, 0, 0)

	valid := General{TruckPlate: "51C-123.45", TruckType: TypeDryBox}

	t.Run("accept a minimal general block", func(t *testing.T) {
		assert.NoError(t, valid.Validate(now))
	})

	t.Run("return error when the plate is empty", func(t *testing.T) {
		g := valid
		g.TruckPlate = ""
		assert.True(t, errs.IsKey(g.Validate(now), "TRUCK_PLATE_REQUIRED"))
	})

	t.Run("return error when the truck type is unknown", func(t *testing.T) {
		g := valid
		g.TruckType = Type("SPACESHIP")
		assert.True(t, errs.IsKey(g.Validate(now), "TRUCK_INVALID_TYPE"))
	})

	t.Run("return error when the trailer type is unknown", func(t *testing.T) {
		g := valid
		bad := TrailerType("SLED")
		g.TrailerType = &bad
		assert.True(t, errs.IsKey(g.Validate(now), "TRUCK_INVALID_TRAILER_TYPE"))
	})

	t.Run("return error when the gps provider is unknown", func(t *testing.T) {
		g := valid
		bad := GPSProvider("GARMIN")
		g.GPSProvider = &bad
		assert.True(t, errs.IsKey(g.Validate(now), "TRUCK_INVALID_GPS_PROVIDER"))
	})

	t.Run("return error when the manufacture date is in the future", func(t *testing.T) {
		g := valid
		g.ManufactureDate = &future
		assert.True(t, errs.IsKey(g.Validate(now), "TRUCK_INVALID_MANUFACTURE_DATE"))
	})

	t.Run("return error when the subsidized effective date is in the future", func(t *testing.T) {
		g := valid
		g.SubsidizedEffectiveDate = &future
		assert.True(t, errs.IsKey(g.Validate(now), "TRUCK_INVALID_SUBSIDIZED_DATE"))
	})

	t.Run("return error when the registration expiry date is in the past", func(t *testing.T) {
		g := valid
		g.RegistrationExpiryDate = &past
		assert.True(t, errs.IsKey(g.Validate(now), "TRUCK_INVALID_REGISTRATION_EXPIRY"))
	})

	t.Run("accept dates that are present and in range", func(t *testing.T) {
		g := valid
		g.ManufactureDate = &past
		g.SubsidizedEffectiveDate = &past
		g.RegistrationExpiryDate = &future
		trailer := TrailerFlatbed
		gps := GPSViettel
		g.TrailerType = &trailer
		g.GPSProvider = &gps
		assert.NoError(t, g.Validate(now))
	})
}

func TestNewTruck(t *testing.T) {
	t.Parallel()

	in := CreateTruckInput{
		OrgID:   "org-1",
		General: General{TruckPlate: "51C-123.45", TruckType: TypeDryBox},
	}

	t.Run("default the status to ACTIVATED", func(t *testing.T) {
		got := NewTruck("org-1", in, "TRK/20260727/00001", "actor-1")
		assert.Equal(t, StatusActivated, got.Status)
		assert.Equal(t, "TRK/20260727/00001", got.Code)
		assert.Equal(t, "org-1", got.OrgID)
		assert.NotEmpty(t, got.ID)
		assert.Equal(t, "actor-1", *got.CreatedByID)
		assert.Equal(t, "actor-1", *got.UpdatedByID)
	})

	t.Run("keep an explicit status", func(t *testing.T) {
		withStatus := in
		withStatus.Status = StatusDeactivate
		got := NewTruck("org-1", withStatus, "TRK/20260727/00002", "actor-1")
		assert.Equal(t, StatusDeactivate, got.Status)
	})
}

func TestToOutput(t *testing.T) {
	t.Parallel()

	t.Run("return nil for a nil truck", func(t *testing.T) {
		assert.Nil(t, ToOutput(nil))
	})

	t.Run("render absent optional fields as zero values", func(t *testing.T) {
		out := ToOutput(&Truck{ID: "truck-1", Status: StatusActivated})
		assert.Empty(t, out.General.TrailerType)
		assert.Empty(t, out.General.GPSProvider)
		assert.Empty(t, out.General.Brand)
		assert.Zero(t, out.Specification.CapacityByTon)
		assert.Nil(t, out.Attachment)
	})

	t.Run("flatten every present optional field", func(t *testing.T) {
		trailer := TrailerTanker
		gps := GPSAdsun
		brand := "Hino"
		tons := 15.0
		attach := []byte(`{"vehicleRegistrations":[]}`)
		when := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

		out := ToOutput(&Truck{
			ID:    "truck-1",
			OrgID: "org-1",
			Code:  "TRK/20260727/00001",
			General: General{
				TruckPlate:      "51C-123.45",
				TruckType:       TypeTractor,
				TrailerType:     &trailer,
				GPSProvider:     &gps,
				Brand:           &brand,
				ManufactureDate: &when,
			},
			Specification: Specification{CapacityByTon: &tons},
			Additional:    Additional{BankExpiry: &when},
			Status:        StatusDeactivate,
			Attachment:    &attach,
			Version:       4,
		})

		assert.Equal(t, "TANKER_TRAILERS", out.General.TrailerType)
		assert.Equal(t, "ADSUN", out.General.GPSProvider)
		assert.Equal(t, "Hino", out.General.Brand)
		assert.Equal(t, 15.0, out.Specification.CapacityByTon)
		assert.Equal(t, &when, out.Additional.BankExpiry)
		assert.Equal(t, "DEACTIVATE", out.Status)
		assert.Equal(t, attach, out.Attachment)
		assert.Equal(t, int32(4), out.Version)
	})
}
