package helpers

import "autogo/internal/resources/model"

var all = []model.Asset{
	buildIndex,
	resolveAgents,
	validateHarness,
	readme,
}

func All() []model.Asset {
	return append([]model.Asset(nil), all...)
}
