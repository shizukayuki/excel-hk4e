package excel

var (
	ExploreAreaTotalExpExcelConfigData []*ExploreAreaTotalExp
	WorldAreaConfigData                []*WorldArea
)

func init() {
	load("ExcelBinOutput/ExploreAreaTotalExpExcelConfigData.json", &ExploreAreaTotalExpExcelConfigData)
	load("ExcelBinOutput/WorldAreaConfigData.json", &WorldAreaConfigData)
}

type WorldArea struct {
	Id                  uint32
	SceneID             uint32
	AreaType            string
	AreaID1             uint32
	AreaID2             uint32
	AreaDefaultLock     bool
	AreaNameTextMapHash TextMapHash
	TowerPointId        uint32
	ElementType         ElementType
	TerrainType         string
	ShowTips            bool
	MinimapScale        float64
}

type ExploreAreaTotalExp struct {
	AreaID          uint32
	TotalExp        uint32
	ReputationRatio float64
}

func FindWorldArea(id uint32) *WorldArea {
	return Find(WorldAreaConfigData, func(v *WorldArea) bool {
		return v.AreaID1 == id && v.AreaID2 == 0
	})
}
