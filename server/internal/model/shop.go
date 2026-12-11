package model

const (
	ShopGroupTypeUnknown      int32 = 0
	ShopGroupTypePremiumShop  int32 = 1
	ShopGroupTypeItemShop     int32 = 3
	ShopGroupTypeExchangeShop int32 = 4
	ShopGroupTypeRecoveryShop int32 = 5
)

type AutoResetType int32

const (
	AutoResetTypeUnknown AutoResetType = 0
	AutoResetTypeNone    AutoResetType = 1
	AutoResetTypeDaily   AutoResetType = 2
	AutoResetTypeMonthly AutoResetType = 3
)

const ShopWeeklyResetPeriodDays int32 = 7
