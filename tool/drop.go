package tool

import (
	"encoding/json"
	"fmt"
	"github.com/iancoleman/orderedmap"
	"math/rand"
	"time"
)

// DropConfig represents the drop configuration
type DropConfig struct {
	cfg              map[int]DropCfgDefine
	dropItemCfg      map[int][]DropDataCfgDefine
	dropAssureMap    map[int][]DropRateCfgDefine
	dropTenAssureMap map[int]DropTenAssureCfgDef
	dropsWeightSum   map[int]float64
	dropsAssure      map[int]float64
	assureIdMap      map[int]AssureIdMap
	random           *rand.Rand
}

// AssureIdMap is a helper struct
type AssureIdMap struct {
	assureId     int
	assureWeight float64
}

// DropCfgDefine defines the drop configuration structure
type DropCfgDefine struct {
	ID       int         `json:"id"`
	Type     int         `json:"type"`
	Nums     map[int]int `json:"num"`
	DropType int         `json:"drop_type"`
	Drops    map[int]int `json:"drops"`
}

// NumWeight defines the number and weight pair
type NumWeight struct {
	Num    int
	Weight float64
}

// DropDataCfgDefine defines the drop data configuration structure
type DropDataCfgDefine struct {
	ID          int
	ChildWeight string
	Num         int
	ItemID      string
	SubType     int
	SubArgs1    string
	SubArgs2    string
	DropsID     int
	Weight      float64
	Limit       int
	AssureID    int
	Count       int
}

// DropRateCfgDefine defines the drop rate configuration structure
type DropRateCfgDefine struct {
	AssureID int
	ID       int
	Num      int
	Rate     float64
}

// DropTenAssureCfgDef defines the drop ten assure configuration structure
type DropTenAssureCfgDef struct {
	ID      int
	Quality int
	DropsID int
}

// ItemData defines the item data structure
type ItemData struct {
	ID      int
	Num     int
	Level   int
	Quality int
}

// DropTransData defines the drop transition data structure
type DropTransData struct {
	RItemList    []ItemData
	DropID       int
	DropsID      int
	LoopMax      int
	TmpPool      map[int][]DropDataCfgDefine
	LimitMap     map[int]int
	DropsIdCount map[int]DropsIdCount
}

// DropsIdCount defines the drops ID count structure
type DropsIdCount struct {
	Count int
}

// NewDropConfig creates a new DropConfig instance
func NewDropConfig() *DropConfig {

	var dropConfig = &DropConfig{
		cfg:              make(map[int]DropCfgDefine),
		dropItemCfg:      make(map[int][]DropDataCfgDefine),
		dropAssureMap:    make(map[int][]DropRateCfgDefine),
		dropTenAssureMap: make(map[int]DropTenAssureCfgDef),
		dropsWeightSum:   make(map[int]float64),
		dropsAssure:      make(map[int]float64),
		assureIdMap:      make(map[int]AssureIdMap),
		random:           rand.New(rand.NewSource(time.Now().UnixNano())),
	}
	var dropJson, _ = GameConfig.Get("drop")
	configs := dropJson.([]interface{})
	for i := 0; i < len(configs); i++ {
		byteData, _ := configs[i].(*orderedmap.OrderedMap).MarshalJSON()
		var data = DropCfgDefine{}
		_ = json.Unmarshal(byteData, &data)
		dropConfig.cfg[data.ID] = data
		fmt.Printf("id:%s \r\n", data.Nums)
	}

	return dropConfig
}

func TestDrop() {
	var _ = NewDropConfig()
}
