package di

// Храним здесь зависимости

type IStatRepository interface {
	AddClick(linkId uint)
}
