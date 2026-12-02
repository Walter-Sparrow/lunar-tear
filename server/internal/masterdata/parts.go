package masterdata

import (
	"fmt"

	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/utils"
)

type partsVariantKey struct {
	partsGroupId          int32
	partsInitialLotteryId int32
	rarityType            model.RarityType
}

type PartsCatalog struct {
	PartsById            map[int32]EntityMParts
	RarityByRarityType   map[model.RarityType]EntityMPartsRarity
	RateByGroupAndLevel  map[int32]map[int32]int32
	PriceByGroupAndLevel map[int32]map[int32]int32
	SellPriceByRarity    map[model.RarityType]NumericalFunc

	PartsStatusMainById  map[int32]EntityMPartsStatusMain
	PartsSeriesByGroupId map[int32]int32

	partsIdByVariant map[partsVariantKey]int32
}

func LoadPartsCatalog() (*PartsCatalog, error) {
	partsRows, err := utils.ReadTable[EntityMParts]("m_parts")
	if err != nil {
		return nil, fmt.Errorf("load parts table: %w", err)
	}

	rarityRows, err := utils.ReadTable[EntityMPartsRarity]("m_parts_rarity")
	if err != nil {
		return nil, fmt.Errorf("load parts rarity table: %w", err)
	}

	rateRows, err := utils.ReadTable[EntityMPartsLevelUpRateGroup]("m_parts_level_up_rate_group")
	if err != nil {
		return nil, fmt.Errorf("load parts level up rate table: %w", err)
	}

	priceRows, err := utils.ReadTable[EntityMPartsLevelUpPriceGroup]("m_parts_level_up_price_group")
	if err != nil {
		return nil, fmt.Errorf("load parts level up price table: %w", err)
	}

	statusMainRows, err := utils.ReadTable[EntityMPartsStatusMain]("m_parts_status_main")
	if err != nil {
		return nil, fmt.Errorf("load parts status main table: %w", err)
	}

	groupRows, err := utils.ReadTable[EntityMPartsGroup]("m_parts_group")
	if err != nil {
		return nil, fmt.Errorf("load parts group table: %w", err)
	}

	partsById := make(map[int32]EntityMParts, len(partsRows))
	partsIdByVariant := make(map[partsVariantKey]int32, len(partsRows))
	for _, p := range partsRows {
		partsById[p.PartsId] = p
		partsIdByVariant[partsVariantKey{p.PartsGroupId, p.PartsInitialLotteryId, p.RarityType}] = p.PartsId
	}

	funcResolver, err := LoadFunctionResolver()
	if err != nil {
		return nil, fmt.Errorf("load function resolver: %w", err)
	}

	rarityByRarityType := make(map[model.RarityType]EntityMPartsRarity, len(rarityRows))
	sellPriceByRarity := make(map[model.RarityType]NumericalFunc, len(rarityRows))
	for _, r := range rarityRows {
		rarityByRarityType[r.RarityType] = r
		if f, ok := funcResolver.Resolve(r.SellPriceNumericalFunctionId); ok {
			sellPriceByRarity[r.RarityType] = f
		}
	}

	rateByGroupAndLevel := make(map[int32]map[int32]int32)
	for _, r := range rateRows {
		if rateByGroupAndLevel[r.PartsLevelUpRateGroupId] == nil {
			rateByGroupAndLevel[r.PartsLevelUpRateGroupId] = make(map[int32]int32)
		}
		rateByGroupAndLevel[r.PartsLevelUpRateGroupId][r.LevelLowerLimit] = r.SuccessRatePermil
	}

	priceByGroupAndLevel := make(map[int32]map[int32]int32)
	for _, p := range priceRows {
		if priceByGroupAndLevel[p.PartsLevelUpPriceGroupId] == nil {
			priceByGroupAndLevel[p.PartsLevelUpPriceGroupId] = make(map[int32]int32)
		}
		priceByGroupAndLevel[p.PartsLevelUpPriceGroupId][p.LevelLowerLimit] = p.Gold
	}

	partsStatusMainById := make(map[int32]EntityMPartsStatusMain, len(statusMainRows))
	for _, r := range statusMainRows {
		partsStatusMainById[r.PartsStatusMainId] = r
	}

	partsSeriesByGroupId := make(map[int32]int32, len(groupRows))
	for _, r := range groupRows {
		partsSeriesByGroupId[r.PartsGroupId] = r.PartsSeriesId
	}

	return &PartsCatalog{
		PartsById:            partsById,
		RarityByRarityType:   rarityByRarityType,
		RateByGroupAndLevel:  rateByGroupAndLevel,
		PriceByGroupAndLevel: priceByGroupAndLevel,
		SellPriceByRarity:    sellPriceByRarity,
		PartsStatusMainById:  partsStatusMainById,
		PartsSeriesByGroupId: partsSeriesByGroupId,
		partsIdByVariant:     partsIdByVariant,
	}, nil
}

func (c *PartsCatalog) PartsIdAtRarity(partsId int32, rarity model.RarityType) int32 {
	p := c.PartsById[partsId]

	return c.partsIdByVariant[partsVariantKey{p.PartsGroupId, p.PartsInitialLotteryId, rarity}]
}
