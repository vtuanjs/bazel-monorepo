//go:build integration

package usecase

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/domain"
	customfieldrepo "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/repository"
	customfielddb "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/custom_field/repository/db"
	"github.com/vtuanjsorg/monorepo/libs/go/errs"
	"github.com/vtuanjsorg/monorepo/libs/go/testutil"
)

const testOrgID = "org-custom-field-test"

type CustomFieldSuite struct {
	testutil.DBSuite
	cmd *Command
	qry *Query
}

func TestCustomFieldSuite(t *testing.T) {
	suite.Run(t, new(CustomFieldSuite))
}

func (s *CustomFieldSuite) SetupSuite() {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "..", "..", "..", "..")
	// .env.local first: godotenv.Load never overwrites a variable that is
	// already set, so the first file to define DATABASE_URL wins. Loading the
	// local override ahead of the shared .env is what makes it an override.
	s.EnvFiles = []string{filepath.Join(root, ".env.local"), filepath.Join(root, ".env")}
	s.DBSuite.SetupSuite()
}

func (s *CustomFieldSuite) SetupTest() {
	s.DBSuite.SetupTest()
	_, err := s.Tx.Exec(s.Ctx, `TRUNCATE custom_field_mappings CASCADE`)
	s.Require().NoError(err)
	_, err = s.Tx.Exec(s.Ctx, `TRUNCATE custom_fields CASCADE`)
	s.Require().NoError(err)

	fieldRepo := customfieldrepo.NewPostgres(s.Pool)
	mappingRepo := customfieldrepo.NewMappingPostgres(s.Pool)
	s.cmd = NewCommand(s.Pool, fieldRepo, mappingRepo)
	s.qry = NewQuery(s.Pool, customfielddb.New())
}

// newField creates a plain TEXT definition and returns its id.
func (s *CustomFieldSuite) newField(name string) string {
	out, err := s.cmd.CreateCustomField(s.Ctx, domain.CreateCustomFieldInput{
		OrgID: testOrgID, Name: name, Type: domain.FieldTypeText,
	})
	s.Require().NoError(err)
	return out.ID
}

// newMapping attaches a fresh definition to ReceiptNote and returns the mapping id.
func (s *CustomFieldSuite) newMapping(name string) string {
	out, err := s.cmd.CreateCustomFieldMapping(s.Ctx, domain.CreateCustomFieldMappingInput{
		OrgID:         testOrgID,
		Entity:        domain.EntityReceiptNote,
		CustomFieldID: s.newField(name),
		DisplayRules:  domain.DisplayRules{DisplayName: name, DisplayOnWeb: true},
	})
	s.Require().NoError(err)
	return out.ID
}

// orderedIDs reads the entity's mappings back in display order.
func (s *CustomFieldSuite) orderedIDs() []string {
	list, err := s.qry.AllCustomFieldMappings(s.Ctx, domain.AllCustomFieldMappingsInput{
		OrgID: testOrgID, Entity: domain.EntityReceiptNote,
	})
	s.Require().NoError(err)
	ids := make([]string, len(list))
	for i := range list {
		ids[i] = list[i].ID
	}
	return ids
}

func (s *CustomFieldSuite) TestCreateField_ThenGet() {
	out, err := s.cmd.CreateCustomField(s.Ctx, domain.CreateCustomFieldInput{
		OrgID: testOrgID, Name: "City", Type: domain.FieldTypeSelect,
		ExtraData: bytesPtr(`{"selectConfig":{"multiple":false,"options":["HN"]}}`),
	})
	s.Require().NoError(err)

	var name, actor string
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT name, created_by_id FROM custom_fields WHERE id = $1`, out.ID,
	).Scan(&name, &actor))
	s.Equal("City", name)
	s.Equal("actor-id", actor)

	got, err := s.qry.GetCustomField(s.Ctx, out.ID, testOrgID)
	s.Require().NoError(err)
	s.Equal(out.ID, got.ID)
}

func (s *CustomFieldSuite) TestCreateField_RejectsDuplicateNameWithinType() {
	s.newField("HoTen")

	// The unique index is case-insensitive, matching the legacy lower-cased _id.
	_, err := s.cmd.CreateCustomField(s.Ctx, domain.CreateCustomFieldInput{
		OrgID: testOrgID, Name: "hoten", Type: domain.FieldTypeText,
	})
	s.True(errs.IsDuplicateError(err), "expected duplicate, got %v", err)
}

func (s *CustomFieldSuite) TestCreateField_AllowsTheSameNameInAnotherType() {
	s.newField("HoTen")

	_, err := s.cmd.CreateCustomField(s.Ctx, domain.CreateCustomFieldInput{
		OrgID: testOrgID, Name: "HoTen", Type: domain.FieldTypeNote,
	})
	s.NoError(err)
}

func (s *CustomFieldSuite) TestUnique_ReportsTakenNames() {
	s.newField("HoTen")

	free, err := s.qry.UniqueCustomField(s.Ctx, domain.UniqueCustomFieldInput{
		OrgID: testOrgID, Name: "DiaChi", Type: domain.FieldTypeText,
	})
	s.Require().NoError(err)
	s.True(free)

	taken, err := s.qry.UniqueCustomField(s.Ctx, domain.UniqueCustomFieldInput{
		OrgID: testOrgID, Name: "hoten", Type: domain.FieldTypeText,
	})
	s.Require().NoError(err)
	s.False(taken)
}

func (s *CustomFieldSuite) TestUpdateField_RefreshesEveryMappingSnapshot() {
	fieldOut, err := s.cmd.CreateCustomField(s.Ctx, domain.CreateCustomFieldInput{
		OrgID: testOrgID, Name: "City", Type: domain.FieldTypeSelect,
		ExtraData: bytesPtr(`{"selectConfig":{"multiple":false,"options":["HN"]}}`),
	})
	s.Require().NoError(err)

	mapping, err := s.cmd.CreateCustomFieldMapping(s.Ctx, domain.CreateCustomFieldMappingInput{
		OrgID: testOrgID, Entity: domain.EntityReceiptNote, CustomFieldID: fieldOut.ID,
		DisplayRules: domain.DisplayRules{DisplayName: "Thanh pho", DisplayOnWeb: true},
	})
	s.Require().NoError(err)

	updated, err := s.cmd.UpdateCustomField(s.Ctx, domain.UpdateCustomFieldInput{
		ID: fieldOut.ID, OrgID: testOrgID, Version: fieldOut.Version,
		ExtraData: bytesPtr(`{"selectConfig":{"multiple":true,"options":["HN","HCM"]}}`),
	})
	s.Require().NoError(err)
	s.Equal(fieldOut.Version+1, updated.Version)

	// The denormalised copy on the mapping must have moved with it.
	var snapshot []byte
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT custom_field_extra_data FROM custom_field_mappings WHERE id = $1`, mapping.ID,
	).Scan(&snapshot))
	s.JSONEq(`{"selectConfig":{"multiple":true,"options":["HN","HCM"]}}`, string(snapshot))
}

func (s *CustomFieldSuite) TestUpdateField_RefusesNonSelectTypes() {
	id := s.newField("HoTen")

	_, err := s.cmd.UpdateCustomField(s.Ctx, domain.UpdateCustomFieldInput{
		ID: id, OrgID: testOrgID, ExtraData: bytesPtr(`{"selectConfig":{}}`),
	})
	s.True(errs.IsValidationError(err), "expected validation error, got %v", err)
}

func (s *CustomFieldSuite) TestDeleteField_CascadesIntoItsMappings() {
	fieldID := s.newField("HoTen")
	mapping, err := s.cmd.CreateCustomFieldMapping(s.Ctx, domain.CreateCustomFieldMappingInput{
		OrgID: testOrgID, Entity: domain.EntityReceiptNote, CustomFieldID: fieldID,
		DisplayRules: domain.DisplayRules{DisplayName: "Ho ten", DisplayOnWeb: true},
	})
	s.Require().NoError(err)

	s.Require().NoError(s.cmd.DeleteCustomField(s.Ctx, domain.DeleteCustomFieldInput{
		ID: fieldID, OrgID: testOrgID,
	}))

	var fieldDeleted, mappingDeleted bool
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT deleted_at IS NOT NULL FROM custom_fields WHERE id = $1`, fieldID,
	).Scan(&fieldDeleted))
	s.True(fieldDeleted)
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT deleted_at IS NOT NULL FROM custom_field_mappings WHERE id = $1`, mapping.ID,
	).Scan(&mappingDeleted))
	s.True(mappingDeleted)

	_, err = s.qry.GetCustomField(s.Ctx, fieldID, testOrgID)
	s.True(errs.IsNotFoundError(err), "expected not found, got %v", err)
}

// Soft-deleted names are free to reuse: the unique index is partial.
func (s *CustomFieldSuite) TestDeleteField_FreesTheName() {
	id := s.newField("HoTen")
	s.Require().NoError(s.cmd.DeleteCustomField(s.Ctx, domain.DeleteCustomFieldInput{ID: id, OrgID: testOrgID}))

	_, err := s.cmd.CreateCustomField(s.Ctx, domain.CreateCustomFieldInput{
		OrgID: testOrgID, Name: "HoTen", Type: domain.FieldTypeText,
	})
	s.NoError(err)
}

func (s *CustomFieldSuite) TestCreateMapping_AppendsToTheDisplayOrder() {
	a := s.newMapping("A")
	b := s.newMapping("B")
	c := s.newMapping("C")

	s.Equal([]string{a, b, c}, s.orderedIDs())

	// The first mapping owns the head flag; the last has no successor.
	var isHead bool
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT is_head FROM custom_field_mappings WHERE id = $1`, a).Scan(&isHead))
	s.True(isHead)
	var next *string
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT next FROM custom_field_mappings WHERE id = $1`, c).Scan(&next))
	s.Nil(next)
}

func (s *CustomFieldSuite) TestCreateMapping_RejectsMappingTheSameFieldTwice() {
	fieldID := s.newField("HoTen")
	input := domain.CreateCustomFieldMappingInput{
		OrgID: testOrgID, Entity: domain.EntityReceiptNote, CustomFieldID: fieldID,
		DisplayRules: domain.DisplayRules{DisplayName: "Ho ten", DisplayOnWeb: true},
	}
	_, err := s.cmd.CreateCustomFieldMapping(s.Ctx, input)
	s.Require().NoError(err)

	_, err = s.cmd.CreateCustomFieldMapping(s.Ctx, input)
	s.True(errs.IsDuplicateError(err), "expected duplicate, got %v", err)
}

// Each (entity, mapping type) pair keeps its own list, so a second entity
// starts a fresh one.
func (s *CustomFieldSuite) TestCreateMapping_KeepsOneListPerEntity() {
	receipt := s.newMapping("A")
	fieldID := s.newField("B")
	picklist, err := s.cmd.CreateCustomFieldMapping(s.Ctx, domain.CreateCustomFieldMappingInput{
		OrgID: testOrgID, Entity: domain.EntityPicklist, CustomFieldID: fieldID,
		DisplayRules: domain.DisplayRules{DisplayName: "B", DisplayOnWeb: true},
	})
	s.Require().NoError(err)

	s.True(picklist.IsHead)
	s.Equal([]string{receipt}, s.orderedIDs())
}

func (s *CustomFieldSuite) TestResortMapping_MovesTheHeadToTheTail() {
	a, b, c := s.newMapping("A"), s.newMapping("B"), s.newMapping("C")

	out, err := s.cmd.ResortCustomFieldMapping(s.Ctx, domain.ResortCustomFieldMappingInput{
		ID: a, OrgID: testOrgID,
	})
	s.Require().NoError(err)
	s.False(out.IsHead)
	s.Equal([]string{b, c, a}, s.orderedIDs())
}

func (s *CustomFieldSuite) TestResortMapping_MovesTheTailToTheHead() {
	a, b, c := s.newMapping("A"), s.newMapping("B"), s.newMapping("C")

	out, err := s.cmd.ResortCustomFieldMapping(s.Ctx, domain.ResortCustomFieldMappingInput{
		ID: c, OrgID: testOrgID, Next: a,
	})
	s.Require().NoError(err)
	s.True(out.IsHead)
	s.Equal([]string{c, a, b}, s.orderedIDs())

	// Exactly one row may claim the head after a move.
	var heads int
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT COUNT(*) FROM custom_field_mappings
		 WHERE org_id = $1 AND entity = 'ReceiptNote' AND is_head AND deleted_at IS NULL`,
		testOrgID).Scan(&heads))
	s.Equal(1, heads)
}

func (s *CustomFieldSuite) TestResortMapping_MovesAMiddleNodeUp() {
	a, b, c := s.newMapping("A"), s.newMapping("B"), s.newMapping("C")

	_, err := s.cmd.ResortCustomFieldMapping(s.Ctx, domain.ResortCustomFieldMappingInput{
		ID: c, OrgID: testOrgID, Next: b,
	})
	s.Require().NoError(err)
	s.Equal([]string{a, c, b}, s.orderedIDs())
}

func (s *CustomFieldSuite) TestResortMapping_IsANoOpWhenAlreadyInPlace() {
	a, b, c := s.newMapping("A"), s.newMapping("B"), s.newMapping("C")

	_, err := s.cmd.ResortCustomFieldMapping(s.Ctx, domain.ResortCustomFieldMappingInput{
		ID: a, OrgID: testOrgID, Next: b,
	})
	s.Require().NoError(err)
	s.Equal([]string{a, b, c}, s.orderedIDs())
}

func (s *CustomFieldSuite) TestResortMapping_RefusesATargetInAnotherEntity() {
	a := s.newMapping("A")
	fieldID := s.newField("B")
	other, err := s.cmd.CreateCustomFieldMapping(s.Ctx, domain.CreateCustomFieldMappingInput{
		OrgID: testOrgID, Entity: domain.EntityPicklist, CustomFieldID: fieldID,
		DisplayRules: domain.DisplayRules{DisplayName: "B", DisplayOnWeb: true},
	})
	s.Require().NoError(err)

	_, err = s.cmd.ResortCustomFieldMapping(s.Ctx, domain.ResortCustomFieldMappingInput{
		ID: a, OrgID: testOrgID, Next: other.ID,
	})
	s.True(errs.IsValidationError(err), "expected validation error, got %v", err)
}

func (s *CustomFieldSuite) TestDeleteMapping_ClosesTheGapInTheOrder() {
	a, b, c := s.newMapping("A"), s.newMapping("B"), s.newMapping("C")

	s.Require().NoError(s.cmd.DeleteCustomFieldMapping(s.Ctx, domain.DeleteCustomFieldMappingInput{
		ID: b, OrgID: testOrgID,
	}))
	s.Equal([]string{a, c}, s.orderedIDs())

	var deleted bool
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT deleted_at IS NOT NULL FROM custom_field_mappings WHERE id = $1`, b).Scan(&deleted))
	s.True(deleted)
}

func (s *CustomFieldSuite) TestDeleteMapping_PromotesTheSuccessorOfTheHead() {
	a, b, c := s.newMapping("A"), s.newMapping("B"), s.newMapping("C")

	s.Require().NoError(s.cmd.DeleteCustomFieldMapping(s.Ctx, domain.DeleteCustomFieldMappingInput{
		ID: a, OrgID: testOrgID,
	}))
	s.Equal([]string{b, c}, s.orderedIDs())

	var isHead bool
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT is_head FROM custom_field_mappings WHERE id = $1`, b).Scan(&isHead))
	s.True(isHead)
}

func (s *CustomFieldSuite) TestUpdateMapping_RewritesDisplayRulesOnly() {
	id := s.newMapping("A")

	out, err := s.cmd.UpdateCustomFieldMapping(s.Ctx, domain.UpdateCustomFieldMappingInput{
		ID: id, OrgID: testOrgID,
		DisplayRules: domain.DisplayRules{
			DisplayName: "Ho va ten", DisplayOnWeb: true, DisplayOnMobile: true,
			IsAllowMobileModified: true, Required: true,
		},
	})
	s.Require().NoError(err)
	s.True(out.IsHead)

	var displayName string
	var required bool
	s.Require().NoError(s.Tx.QueryRow(s.Ctx,
		`SELECT display_name, required FROM custom_field_mappings WHERE id = $1`, id,
	).Scan(&displayName, &required))
	s.Equal("Ho va ten", displayName)
	s.True(required)
}

func (s *CustomFieldSuite) TestAllUnmapped_ExcludesAlreadyMappedFields() {
	mapped := s.newField("A")
	free := s.newField("B")
	_, err := s.cmd.CreateCustomFieldMapping(s.Ctx, domain.CreateCustomFieldMappingInput{
		OrgID: testOrgID, Entity: domain.EntityReceiptNote, CustomFieldID: mapped,
		DisplayRules: domain.DisplayRules{DisplayName: "A", DisplayOnWeb: true},
	})
	s.Require().NoError(err)

	list, err := s.qry.AllUnmappedCustomFields(s.Ctx, domain.AllUnmappedCustomFieldsInput{
		OrgID: testOrgID, Entity: domain.EntityReceiptNote,
	})
	s.Require().NoError(err)
	s.Require().Len(list, 1)
	s.Equal(free, list[0].ID)
}

func (s *CustomFieldSuite) TestAllUnmapped_SeparatesSignatureFields() {
	s.newField("A")
	_, err := s.cmd.CreateCustomField(s.Ctx, domain.CreateCustomFieldInput{
		OrgID: testOrgID, Name: "Ky", Type: domain.FieldTypeSignature,
	})
	s.Require().NoError(err)

	fields, err := s.qry.AllUnmappedCustomFields(s.Ctx, domain.AllUnmappedCustomFieldsInput{
		OrgID: testOrgID, Entity: domain.EntityReceiptNote, MappingType: domain.MappingTypeField,
	})
	s.Require().NoError(err)
	s.Require().Len(fields, 1)
	s.Equal("A", fields[0].Name)

	signatures, err := s.qry.AllUnmappedCustomFields(s.Ctx, domain.AllUnmappedCustomFieldsInput{
		OrgID: testOrgID, Entity: domain.EntityReceiptNote, MappingType: domain.MappingTypeSignature,
	})
	s.Require().NoError(err)
	s.Require().Len(signatures, 1)
	s.Equal("Ky", signatures[0].Name)
}

func (s *CustomFieldSuite) TestList_IsScopedToTheOrg() {
	s.newField("A")

	_, total, err := s.qry.ListCustomFields(s.Ctx, domain.ListCustomFieldsInput{
		OrgID: "some-other-org", Limit: 20,
	})
	s.Require().NoError(err)
	s.EqualValues(0, total)
}

func (s *CustomFieldSuite) TestList_FiltersByTypeAndSearch() {
	s.newField("HoTen")
	s.newField("DiaChi")
	_, err := s.cmd.CreateCustomField(s.Ctx, domain.CreateCustomFieldInput{
		OrgID: testOrgID, Name: "GhiChu", Type: domain.FieldTypeNote,
	})
	s.Require().NoError(err)

	text := domain.FieldTypeText
	_, total, err := s.qry.ListCustomFields(s.Ctx, domain.ListCustomFieldsInput{
		OrgID: testOrgID, Type: &text, Limit: 20,
	})
	s.Require().NoError(err)
	s.EqualValues(2, total)

	list, total, err := s.qry.ListCustomFields(s.Ctx, domain.ListCustomFieldsInput{
		OrgID: testOrgID, Type: &text, Search: "hoten", Limit: 20,
	})
	s.Require().NoError(err)
	s.EqualValues(1, total)
	s.Require().Len(list, 1)
	s.Equal("HoTen", list[0].Name)
}

func (s *CustomFieldSuite) TestMobileList_NarrowsToMobileMappings() {
	fieldA := s.newField("A")
	_, err := s.cmd.CreateCustomFieldMapping(s.Ctx, domain.CreateCustomFieldMappingInput{
		OrgID: testOrgID, Entity: domain.EntityReceiptNote, CustomFieldID: fieldA,
		DisplayRules: domain.DisplayRules{DisplayName: "A", DisplayOnMobile: true},
	})
	s.Require().NoError(err)
	s.newMapping("B") // web only

	list, err := s.qry.AllCustomFieldMappings(s.Ctx, domain.AllCustomFieldMappingsInput{
		OrgID: testOrgID, Entity: domain.EntityReceiptNote, MobileOnly: true,
	})
	s.Require().NoError(err)
	s.Require().Len(list, 1)
	s.Equal("A", list[0].DisplayName)
}
