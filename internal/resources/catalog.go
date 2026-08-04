package resources

import (
	"autogo/internal/resources/blocks"
	"autogo/internal/resources/guides"
	"autogo/internal/resources/helpers"
	"autogo/internal/resources/model"
	"autogo/internal/resources/skills"
	"autogo/internal/resources/templates"
	"autogo/internal/resources/workflows"
)

type Asset = model.Asset
type Block = model.Block

const (
	ModeFile       = model.ModeFile
	ModeExecutable = model.ModeExecutable
)

var catalogFiles = func() []Asset {
	files := make([]Asset, 0, 44)
	files = append(files, guides.All()...)
	files = append(files, helpers.All()...)
	files = append(files, skills.All()...)
	files = append(files, templates.All()...)
	files = append(files, workflows.All()...)
	return files
}()

var catalogBlocks = blocks.All()

// Files returns a copy of the complete-file resource catalog.
func Files() []Asset {
	return append([]Asset(nil), catalogFiles...)
}

// Blocks returns a copy of the managed-block resource catalog.
func Blocks() []Block {
	return append([]Block(nil), catalogBlocks...)
}
