package usecase

import "github.com/vtuanjsorg/monorepo/apps/wms-service/internal/modules/metadata/domain"

// Code generated from wareflex-monorepo/packages/common-data. DO NOT EDIT BY HAND.
//
// These are the system reference-data catalogs the legacy generateData task
// seeded per tenant (common-data/lib/product + common-data/lib/warehouse).
// The legacy fixed UUIDs are intentionally NOT carried over: they were unique
// per tenant database, whereas this service keeps one shared table keyed by
// org_id. Rows get fresh uuidv7 ids; a data migration matches old to new on
// (org_id, type, en).

type seedEntry struct {
	Type domain.Type
	No   int32
	Vi   string
	En   string
	Abr  string
}

// systemCatalog is every system entry seeded by ResyncMetadata.
var systemCatalog = []seedEntry{
	{Type: domain.TypeProductType, No: 1, Vi: "Quần áo nam giới", En: "Men Clothes"},
	{Type: domain.TypeProductType, No: 2, Vi: "Quần áo phụ nữ", En: "Women Clothes"},
	{Type: domain.TypeProductType, No: 3, Vi: "Di động & Phụ kiện", En: "Mobile & Gadgets"},
	{Type: domain.TypeProductType, No: 4, Vi: "Mẹ, Trẻ em & Trẻ sơ sinh", En: "Moms, Kids & Babies"},
	{Type: domain.TypeProductType, No: 5, Vi: "Điện tử dân dụng", En: "Consumer Electronics"},
	{Type: domain.TypeProductType, No: 6, Vi: "Nhà ở", En: "Home & Living"},
	{Type: domain.TypeProductType, No: 7, Vi: "Máy tính & Phụ kiện", En: "Computer & Accessories"},
	{Type: domain.TypeProductType, No: 8, Vi: "Làm đẹp", En: "Beauty"},
	{Type: domain.TypeProductType, No: 9, Vi: "Máy ảnh", En: "Cameras"},
	{Type: domain.TypeProductType, No: 10, Vi: "Sức khỏe", En: "Health"},
	{Type: domain.TypeProductType, No: 11, Vi: "Đồng hồ", En: "Watches"},
	{Type: domain.TypeProductType, No: 12, Vi: "Giày nữ", En: "Women Shoes"},
	{Type: domain.TypeProductType, No: 13, Vi: "Giày nam", En: "Men Shoes"},
	{Type: domain.TypeProductType, No: 14, Vi: "Túi xách nữ", En: "Women Bags"},
	{Type: domain.TypeProductType, No: 15, Vi: "Đồ gia dụng", En: "Home Appliances"},
	{Type: domain.TypeProductType, No: 16, Vi: "Phụ kiện thời trang", En: "Fashion Accessories"},
	{Type: domain.TypeProductType, No: 17, Vi: "Thể thao & Ngoài trời", En: "Sport & Outdoor"},
	{Type: domain.TypeProductType, No: 18, Vi: "Cửa hàng tạp hóa", En: "Grocery"},
	{Type: domain.TypeProductType, No: 19, Vi: "Ô tô", En: "Automotive"},
	{Type: domain.TypeProductType, No: 20, Vi: "Sách & Văn phòng phẩm", En: "Books & Stationery"},
	{Type: domain.TypeProductType, No: 21, Vi: "Túi xách nam", En: "Men Bags"},
	{Type: domain.TypeProductType, No: 22, Vi: "Thời trang trẻ em", En: "Kid Fashion"},
	{Type: domain.TypeProductType, No: 23, Vi: "Đồ chơi", En: "Toys"},
	{Type: domain.TypeProductType, No: 24, Vi: "Chăm sóc nhà cửa", En: "Home care"},
	{Type: domain.TypeProductType, No: 25, Vi: "Vật nuôi", En: "Pets"},
	{Type: domain.TypeProductType, No: 26, Vi: "Vé, Voucher & Dịch vụ", En: "Tickets, Vouchers & Services"},
	{Type: domain.TypeProductType, No: 27, Vi: "Công cụ & Cải thiện Nhà cửa", En: "Tools & Home Improvement"},
	{Type: domain.TypeProductType, No: 28, Vi: "Hàng tiêu dùng nhanh", En: "FMCG"},
	{Type: domain.TypeProductUOM, No: 1, Vi: "bộ", En: "set", Abr: "SET"},
	{Type: domain.TypeProductUOM, No: 2, Vi: "tá", En: "dozen", Abr: "DZN"},
	{Type: domain.TypeProductUOM, No: 3, Vi: "tổng trọng lượng", En: "gross", Abr: "GRO"},
	{Type: domain.TypeProductUOM, No: 4, Vi: "nghìn", En: "thousand", Abr: "TH"},
	{Type: domain.TypeProductUOM, No: 5, Vi: "cái/chiếc/cục", En: "piece", Abr: "PCE"},
	{Type: domain.TypeProductUOM, No: 6, Vi: "đôi/cặp", En: "pair", Abr: "PR"},
	{Type: domain.TypeProductUOM, No: 7, Vi: "mét", En: "meter", Abr: "MTR"},
	{Type: domain.TypeProductUOM, No: 8, Vi: "mét vuông", En: "square metre", Abr: "MTK"},
	{Type: domain.TypeProductUOM, No: 9, Vi: "gam", En: "gram", Abr: "GRM"},
	{Type: domain.TypeProductUOM, No: 10, Vi: "kilogam", En: "kilogram", Abr: "KGM"},
	{Type: domain.TypeProductUOM, No: 11, Vi: "tấn", En: "tonne (metric ton)", Abr: "TNE"},
	{Type: domain.TypeProductUOM, No: 12, Vi: "tấn ngắn", En: "short ton", Abr: "STN"},
	{Type: domain.TypeProductUOM, No: 13, Vi: "tấn dài", En: "long ton", Abr: "LTN"},
	{Type: domain.TypeProductUOM, No: 14, Vi: "trọng tải", En: "displacement tonnage", Abr: "DPT"},
	{Type: domain.TypeProductUOM, No: 15, Vi: "tổng trọng tải", En: "gross ton", Abr: "GT"},
	{Type: domain.TypeProductUOM, No: 16, Vi: "mili lít", En: "millilitre", Abr: "MLT"},
	{Type: domain.TypeProductUOM, No: 17, Vi: "lít", En: "litre", Abr: "LTR"},
	{Type: domain.TypeProductUOM, No: 18, Vi: "chai/lọ/tuýp", En: "bottle", Abr: "UNA"},
	{Type: domain.TypeProductUOM, No: 19, Vi: "thùng", En: "barrel", Abr: "BBL"},
	{Type: domain.TypeProductUOM, No: 20, Vi: "mili mét", En: "millimetre", Abr: "MMTR"},
	{Type: domain.TypeProductUOM, No: 21, Vi: "mili gam", En: "milligram", Abr: "MGRM"},
	{Type: domain.TypeProductUOM, No: 22, Vi: "tấm", En: "plate", Abr: "TAM"},
	{Type: domain.TypeProductUOM, No: 23, Vi: "túi", En: "bag", Abr: "BAG"},
	{Type: domain.TypeProductUOM, No: 24, Vi: "sợi", En: "fibre metre", Abr: "SOI"},
	{Type: domain.TypeProductUOM, No: 25, Vi: "bản", En: "page – hardcopy", Abr: "BAN"},
	{Type: domain.TypeProductUOM, No: 26, Vi: "gói/kiện", En: "package", Abr: "PKG"},
	{Type: domain.TypeProductUOM, No: 27, Vi: "lô (nhiều cái)", En: "lot (unit of weight)", Abr: "LOT"},
	{Type: domain.TypeProductUOM, No: 28, Vi: "container", En: "container", Abr: "CONT"},
	{Type: domain.TypeProductUOM, No: 29, Vi: "tờ", En: "sheet", Abr: "TO"},
	{Type: domain.TypeProductUOM, No: 30, Vi: "ram", En: "ream", Abr: "RAM"},
	{Type: domain.TypeProductUOM, No: 31, Vi: "rổ", En: "basket", Abr: "BICH"},
	{Type: domain.TypeProductUOM, No: 32, Vi: "cuộn", En: "roll", Abr: "ROL"},
	{Type: domain.TypeProductUOM, No: 33, Vi: "bảng", En: "board", Abr: "BANG"},
	{Type: domain.TypeProductUOM, No: 34, Vi: "ống", En: "tube", Abr: "PIP"},
	{Type: domain.TypeProductUOM, No: 35, Vi: "liều", En: "dose", Abr: "LIEU"},
	{Type: domain.TypeProductUOM, No: 36, Vi: "mm³", En: "cubic millimetre", Abr: "MM3"},
	{Type: domain.TypeProductUOM, No: 37, Vi: "cm³", En: "cubic centimetre", Abr: "CM3"},
	{Type: domain.TypeProductUOM, No: 38, Vi: "mm²", En: "square millimetre", Abr: "MM2"},
	{Type: domain.TypeProductUOM, No: 39, Vi: "cm²", En: "square centimetre", Abr: "CM2"},
	{Type: domain.TypeProductUOM, No: 40, Vi: "dm²", En: "square decimetre", Abr: "DM2"},
	{Type: domain.TypeProductUOM, No: 41, Vi: "dm", En: "decimetre", Abr: "DM"},
	{Type: domain.TypeProductUOM, No: 42, Vi: "vỉ", En: "vial", Abr: "VI"},
	{Type: domain.TypeProductUOM, No: 43, Vi: "pallet", En: "pallet", Abr: "PAL"},
	{Type: domain.TypeProductUOM, No: 44, Vi: "hộp", En: "box", Abr: "BOX"},
	{Type: domain.TypeProductUOM, No: 45, Vi: "thùng carton", En: "carton", Abr: "CAR"},
	{Type: domain.TypeProductUOM, No: 46, Vi: "ống cuộn/lọn", En: "reel", Abr: "REL"},
	{Type: domain.TypeProductUOM, No: 47, Vi: "bao", En: "sack", Abr: "SAK"},
	{Type: domain.TypeProductUOM, No: 48, Vi: "két", En: "case", Abr: "CAS"},
	{Type: domain.TypeProductUOM, No: 49, Vi: "lốc", En: "batch", Abr: "BAT"},
	{Type: domain.TypeProductUOM, No: 50, Vi: "container 20", En: "container 20", Abr: "20F"},
	{Type: domain.TypeProductUOM, No: 51, Vi: "container 40", En: "container 40", Abr: "40F"},
	{Type: domain.TypeProductUOM, No: 52, Vi: "bó", En: "bundle", Abr: "BUN"},
	{Type: domain.TypeProductUOM, No: 53, Vi: "trống", En: "drum", Abr: "DRU"},
	{Type: domain.TypeProductUOM, No: 54, Vi: "can", En: "can", Abr: "CAN"},
	{Type: domain.TypeProductUOM, No: 55, Vi: "bồn", En: "tank", Abr: "TAN"},
	{Type: domain.TypeProductUOM, No: 56, Vi: "thúng", En: "crate", Abr: "CRA"},
	{Type: domain.TypeProductUOM, No: 57, Vi: "Lon", En: "Can", Abr: "CAN"},
	{Type: domain.TypeProductUOM, No: 58, Vi: "Gói", En: "pack", Abr: "PAC"},
	{Type: domain.TypeWarehouseType, No: 1, Vi: "Kho ngoài trời", En: "Open yard warehouse"},
	{Type: domain.TypeWarehouseType, No: 2, Vi: "Kho thường (không có kệ)", En: "General warehouse"},
	{Type: domain.TypeWarehouseType, No: 3, Vi: "Kho thường (có kệ)", En: "Ambient warehouse"},
	{Type: domain.TypeWarehouseType, No: 4, Vi: "Kho kiểm soát nhiệt độ", En: "Temperature controlled warehouse"},
	{Type: domain.TypeWarehouseType, No: 5, Vi: "Kho thương mại điện tử", En: "E-commerce fulfilment warehouse"},
	{Type: domain.TypeComboUOM, No: 1, Vi: "combo", En: "combo", Abr: "CBO"},
}
