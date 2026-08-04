package workflows

import "autogo/internal/resources/model"

var all = []model.Asset{
	risk,
	skillGraph,
}

func All() []model.Asset {
	return append([]model.Asset(nil), all...)
}
