package model

type LanguageType int32

const (
	LanguageTypeUnknown LanguageType = 0
	LanguageTypeJa      LanguageType = 1
	LanguageTypeEn      LanguageType = 2
	LanguageTypeKo      LanguageType = 3
)

func LanguageTypeFromName(name string) LanguageType {
	switch name {
	case "Japanese":
		return LanguageTypeJa
	case "Korean":
		return LanguageTypeKo
	}

	return LanguageTypeEn
}
