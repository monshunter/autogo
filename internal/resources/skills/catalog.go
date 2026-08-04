package skills

import "autogo/internal/resources/model"

var all = []model.Asset{
	bugReport,
	changeClose,
	changeImplement,
	changeIntake,
	changeReview,
	deploy,
	designReview,
	e2eRun,
	envManage,
	harnessEvolve,
	harnessInit,
	investigate,
	planReview,
	planWrite,
	sessionReview,
	solutionDesign,
	specReview,
	specWrite,
	tdd,
	workContinue,
}

func All() []model.Asset {
	return append([]model.Asset(nil), all...)
}
