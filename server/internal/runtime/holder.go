// Package runtime owns the live, hot-swappable view of master data.
//
// The Holder atomically swaps a *Catalogs aggregate every time the operator
// asks the server to re-read assets/release/20240404193219.bin.e (typically via
// the admin webhook in cmd/lunar-tear/admin.go). gRPC services hold a *Holder
// and call Get() at the start of each RPC, so they always see a consistent
// snapshot.
package runtime

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"lunar-tear/server/internal/campaign"
	"lunar-tear/server/internal/gacha"
	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/masterdata/memorydb"
	"lunar-tear/server/internal/missionflow"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/questflow"
	"lunar-tear/server/internal/store"
	"lunar-tear/server/internal/userdata"
)

// Catalogs is an immutable snapshot of every catalog and catalog-derived
// handler the server needs at runtime. A new *Catalogs is built from scratch
// on every reload and atomically published via Holder.
type Catalogs struct {
	MasterDataStamp     uint64
	GameConfig          *masterdata.GameConfig
	Parts               *masterdata.PartsCatalog
	Quest               *masterdata.QuestCatalog
	GachaEntries        []store.GachaCatalogEntry
	GachaMedals         map[int32]masterdata.GachaMedalInfo
	GachaPool           *masterdata.GachaCatalog
	Shop                *masterdata.ShopCatalog
	DupExchange         map[int32][]model.DupExchangeEntry
	ConditionResolver   *masterdata.ConditionResolver
	CageOrnament        *masterdata.CageOrnamentCatalog
	LoginBonus          *masterdata.LoginBonusCatalog
	CharacterViewer     *masterdata.CharacterViewerCatalog
	Omikuji             *masterdata.OmikujiCatalog
	Material            *masterdata.MaterialCatalog
	ConsumableItem      *masterdata.ConsumableItemCatalog
	Costume             *masterdata.CostumeCatalog
	CostumeBonus        *masterdata.CostumeBonusCatalog
	Weapon              *masterdata.WeaponCatalog
	Explore             *masterdata.ExploreCatalog
	Gimmick             *masterdata.GimmickCatalog
	PortalCageFruit     *masterdata.PortalCageFruit
	CharacterBoard      *masterdata.CharacterBoardCatalog
	CharacterRebirth    *masterdata.CharacterRebirthCatalog
	Companion           *masterdata.CompanionCatalog
	SideStory           *masterdata.SideStoryCatalog
	BigHunt             *masterdata.BigHuntCatalog
	Tower               *masterdata.TowerCatalog
	Labyrinth           *masterdata.LabyrinthCatalog
	Pvp                 *masterdata.PvpCatalog
	PvpOpponent         *masterdata.PvpOpponentCatalog
	DeckPower           *masterdata.DeckPowerCatalog
	Campaign            *campaign.Catalog
	Mission             *missionflow.Catalog
	WebviewPanelMission *masterdata.WebviewPanelMissionCatalog

	UserdataRefs *userdata.MasterRefs
	QuestHandler *questflow.QuestHandler
	GachaHandler *gacha.GachaHandler

	CompanionDupExchange map[int32][]model.DupExchangeEntry
}

type Holder struct {
	binPath string
	mu      sync.Mutex
	cur     atomic.Pointer[Catalogs]
}

func NewHolder(binPath string) (*Holder, error) {
	h := &Holder{binPath: binPath}
	if err := h.Reload(); err != nil {
		return nil, err
	}
	return h, nil
}

func (h *Holder) Reload() error {
	h.mu.Lock()
	defer h.mu.Unlock()

	data, err := memorydb.Load(h.binPath)
	if err != nil {
		return fmt.Errorf("memorydb.Load: %w", err)
	}

	prev := memorydb.Activate(data)
	c, err := buildCatalogs()
	if err != nil {
		memorydb.Activate(prev)
		return fmt.Errorf("buildCatalogs: %w", err)
	}

	c.MasterDataStamp = memorydb.Stamp()
	userdata.SetMasterRefs(c.UserdataRefs)
	h.cur.Store(c)

	return nil
}

func (h *Holder) Get() *Catalogs {
	return h.cur.Load()
}

func (h *Holder) EvaluateMissions(before, after *store.UserState, now time.Time) {
	h.Get().Mission.Evaluate(before, after, now)
}
