package blocks

import "autogo/internal/resources/model"

var all = []model.Block{
	docs,
	docsReadme,
	root,
}

func All() []model.Block {
	return append([]model.Block(nil), all...)
}
