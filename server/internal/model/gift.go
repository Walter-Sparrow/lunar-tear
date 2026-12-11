package model

type GiftTextId int32

const (
	GiftTextIdLoginBonus   GiftTextId = 3
	GiftTextIdArenaWeekly  GiftTextId = 4
	GiftTextIdArenaRanking GiftTextId = 5

	GiftTextIdPossessionLimitOverflow GiftTextId = 11

	GiftTextIdPremiumShopOverflow  GiftTextId = 31
	GiftTextIdExchangeShopOverflow GiftTextId = 32
)
