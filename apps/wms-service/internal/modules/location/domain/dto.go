package domain

// ProvinceOutput, DistrictOutput and WardOutput are read models over the
// global Vietnam administrative-division tables. There is no create/update
// path: the catalog is loaded by the data migration, so this module has no
// aggregate, no repository interface and no command usecase.

type ProvinceOutput struct {
	ID                 string
	Name               string
	NameWithType       string
	Type               string
	Slug               string
	Lat                float64
	Long               float64
	ThirdPartyLogistic []byte
}

type DistrictOutput struct {
	ID                 string
	ParentCode         string
	Name               string
	NameWithType       string
	Type               string
	Slug               string
	Path               string
	PathWithType       string
	Latitude           float64
	Longitude          float64
	ThirdPartyLogistic []byte
}

type WardOutput struct {
	ID                 string
	ParentCode         string
	Name               string
	NameWithType       string
	Type               string
	Slug               string
	Path               string
	PathWithType       string
	Latitude           float64
	Longitude          float64
	ThirdPartyLogistic []byte
}
