package routes

import (
			"backend/cms/controllers"
			"backend/cms/repositories"
			"backend/cms/services"
			"backend/shared/httpapi"
			"backend/shared/models/enums"
			"log/slog"
			"net/http"

			"github.com/danielgtaylor/huma/v2"
			"gorm.io/gorm"
)

func CaseRoutes(api huma.API, db *gorm.DB, certificates *services.CertificateService, logger *slog.Logger, optionService *services.OptionService) {
			caseModelRepo := repositories.NewCaseRepository(db)
			moduleRepo := repositories.NewModuleRepository(db)
			moduleService := services.NewModuleService(moduleRepo, certificates, logger)
			questionRepo := repositories.NewQuestionRepository(db)
			questionService := services.NewQuestionService(questionRepo, optionService)
			caseModelService := services.NewCaseService(caseModelRepo, moduleService, questionService)
			caseModelController := controllers.NewCaseController(caseModelService, moduleService, questionService)

			cases := huma.NewGroup(api, "/cases")
			cases.UseSimpleModifier(huma.OperationTags("Cases"))
			httpapi.RequirePermission(cases, enums.PermissionResourceCases)

			huma.Register(cases, huma.Operation{
				OperationID: "GetCases",
				Method:      http.MethodGet,
				Path:        "",
				Summary:     "List cases",
			}, caseModelController.GetCases)

			huma.Register(cases, huma.Operation{
				OperationID: "GetCase",
				Method:      http.MethodGet,
				Path:        "/{id}",
				Summary:     "Get a case",
				Errors:      []int{http.StatusNotFound},
			}, caseModelController.GetCase)

			huma.Register(cases, huma.Operation{
				OperationID:   "PostCase",
				Method:        http.MethodPost,
				Path:          "",
				Summary:       "Create a case",
				DefaultStatus: http.StatusCreated,
				Errors:        []int{http.StatusConflict},
			}, caseModelController.PostCase)

			huma.Register(cases, huma.Operation{
				OperationID: "UpdateCase",
				Method:      http.MethodPut,
				Path:        "/{id}",
				Summary:     "Replace a case",
				Errors:      []int{http.StatusNotFound, http.StatusConflict},
			}, caseModelController.UpdateCase)

			huma.Register(cases, huma.Operation{
				OperationID:   "DeleteCase",
				Method:        http.MethodDelete,
				Path:        "/{id}",
				Summary:       "Delete a case",
				DefaultStatus: http.StatusNoContent,
				Errors:        []int{http.StatusNotFound},
			}, caseModelController.DeleteCase)

			huma.Register(cases, huma.Operation{
				OperationID:   "PostCompleteCase",
				Method:        http.MethodPost,
				Path:          "/complete",
				Summary:       "Create a complete case",
				DefaultStatus: http.StatusCreated,
				Errors:        []int{http.StatusConflict},
			}, caseModelController.PostCompleteCase)

			huma.Register(cases, huma.Operation{
				OperationID: "GetCaseComplete",
				Method:      http.MethodGet,
				Path:        "/{id}/complete",
				Summary:     "Get a complete case",
				Description: "The case with its questions, their options and its terms. Also needs read access to questions, options and terms.",
				Errors:      []int{http.StatusNotFound},
			}, caseModelController.GetCaseComplete)

			huma.Register(cases, huma.Operation{
				OperationID: "UpdateCaseComplete",
				Method:      http.MethodPut,
				Path:        "/{id}/complete",
				Summary:     "Replace a complete case",
				Description: "Replaces the case with its questions, their options and its terms at once. Existing ones keep their UUID, " +
					"ones that are left out are deleted and ones with an unknown or no UUID are created. " +
					"Give a new question a placeholder UUID to refer to it from next_question_uuid or start_question_uuid. " +
					"Also needs write access to questions, options and terms.",
				Errors: []int{http.StatusNotFound, http.StatusConflict},
			}, caseModelController.UpdateCaseComplete)
		}
