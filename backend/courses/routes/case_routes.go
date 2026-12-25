package routes

import (
	"backend/courses/controllers"
	"backend/courses/repositories"
	"backend/courses/services"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"gorm.io/gorm"
)

func CaseRoutes(api huma.API, db *gorm.DB) {
	caseRepo := repositories.NewCaseRepository(db)
	progressRepo := repositories.NewUserCaseProgressRepository(db)
	caseService := services.NewCaseService(caseRepo, progressRepo)
	caseController := controllers.NewCaseController(caseService)

	cases := huma.NewGroup(api, "/modules/{moduleId}/cases")
	cases.UseSimpleModifier(huma.OperationTags("Cases"))

	huma.Register(cases, huma.Operation{
		OperationID: "GetCases",
		Method:      http.MethodGet,
		Path:        "",
		Summary:     "List the cases of a module",
		Description: "Ordered by sort_index, each with the current user's progress.",
	}, caseController.GetCases)

	huma.Register(cases, huma.Operation{
		OperationID: "GetCase",
		Method:      http.MethodGet,
		Path:        "/{caseId}",
		Summary:     "Get a case of a module",
		Description: "Includes the current user's progress.",
		Errors:      []int{http.StatusNotFound},
	}, caseController.GetCase)

	huma.Register(cases, huma.Operation{
		OperationID: "StartCase",
		Method:      http.MethodPost,
		Path:        "/{caseId}/start",
		Summary:     "Start a case",
		Description: "Puts the current user on the start question of the case. " +
			"Starting a case that is already in progress resumes it at the current question. " +
			"A failed case is retried from the start question. A completed case can't be started again: reset it to retry it.",
		Errors: []int{http.StatusNotFound, http.StatusConflict},
	}, caseController.StartCase)

	huma.Register(cases, huma.Operation{
		OperationID: "ResetCase",
		Method:      http.MethodPost,
		Path:        "/{caseId}/reset",
		Summary:     "Reset a case",
		Description: "Puts the current user back on the start question of the case, so they can do it again. " +
			"Works on a completed or failed case, and restarts a case in progress from the beginning. " +
			"The progress no longer counts as completed until the case is passed again, " +
			"but a certificate already issued for the module is kept. While that is still valid, passing the case again doesn't issue a new one.",
		Errors: []int{http.StatusNotFound, http.StatusConflict},
	}, caseController.ResetCase)
}
