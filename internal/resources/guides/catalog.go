package guides

import "autogo/internal/resources/model"

var all = []model.Asset{
	index,
	readme,
	version,
}

func All() []model.Asset {
	return append([]model.Asset(nil), all...)
}
