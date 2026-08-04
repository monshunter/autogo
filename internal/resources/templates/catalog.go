package templates

import "autogo/internal/resources/model"

var all = []model.Asset{
	componentInstructions,
	documentsAdr,
	documentsBug,
	documentsDesign,
	documentsEvolution,
	documentsJournal,
	documentsOperation,
	documentsPlan,
	documentsReview,
	documentsScenario,
	documentsSpec,
	projectInstructionsContext,
	projectPROGRESS,
	projectWORKGRAPH,
	workspaceINDEX,
	workspaceREADME,
}

func All() []model.Asset {
	return append([]model.Asset(nil), all...)
}
