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
		}
