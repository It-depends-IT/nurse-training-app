package routes

import (
	"backend/cms/controllers"
	"backend/cms/repositories"
	"backend/cms/services"
	"backend/shared/httpapi"
	"backend/shared/models/enums"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"gorm.io/gorm"
)

func QuestionRoutes(api huma.API, db *gorm.DB) {
	questionRepo := repositories.NewQuestionRepository(db)
	optionRepo := repositories.NewOptionRepository(db)
	optionService := services.NewOptionService(optionRepo)
	questionService := services.NewQuestionService(questionRepo, optionService)
	questionController := controllers.NewQuestionController(questionService)

	questions := huma.NewGroup(api, "/questions")
	questions.UseSimpleModifier(huma.OperationTags("Questions"))
	httpapi.RequirePermission(questions, enums.PermissionResourceQuestions)

	huma.Register(questions, huma.Operation{
		OperationID: "GetQuestions",
		Method:      http.MethodGet,
		Path:        "",
		Summary:     "List questions",
	}, questionController.GetQuestions)

	huma.Register(questions, huma.Operation{
		OperationID: "GetQuestion",
		Method:      http.MethodGet,
		Path:        "/{id}",
		Summary:     "Get a question",
		Errors:      []int{http.StatusNotFound},
	}, questionController.GetQuestion)

	huma.Register(questions, huma.Operation{
		OperationID:   "PostQuestion",
		Method:        http.MethodPost,
		Path:          "",
		Summary:       "Create a question",
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusConflict},
	}, questionController.PostQuestion)

	huma.Register(questions, huma.Operation{
		OperationID: "UpdateQuestion",
		Method:      http.MethodPut,
		Path:        "/{id}",
		Summary:     "Replace a question",
		Errors:      []int{http.StatusNotFound, http.StatusConflict},
	}, questionController.UpdateQuestion)

	huma.Register(questions, huma.Operation{
		OperationID:   "DeleteQuestion",
		Method:        http.MethodDelete,
		Path:          "/{id}",
		Summary:       "Delete a question",
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusNotFound},
	}, questionController.DeleteQuestion)

	huma.Register(questions, huma.Operation{
		OperationID: "GetQuestionComplete",
		Method:      http.MethodGet,
		Path:        "/{id}/complete",
		Summary:     "Get a complete question",
		Errors:      []int{http.StatusNotFound},
	}, questionController.GetQuestionComplete)

	huma.Register(questions, huma.Operation{
		OperationID:   "PostQuestionComplete",
		Method:        http.MethodPost,
		Path:          "/complete",
		Summary:       "Create a complete question",
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusConflict},
	}, questionController.PostQuestionComplete)

	huma.Register(questions, huma.Operation{
		OperationID: "UpdateQuestionComplete",
		Method:      http.MethodPut,
		Path:        "/{id}/complete",
		Summary:     "Update a complete question",
		Errors:      []int{http.StatusNotFound, http.StatusConflict},
	}, questionController.UpdateQuestionComplete)

	huma.Register(questions, huma.Operation{
		OperationID:   "PostQuestionCompleteBulk",
		Method:        http.MethodPost,
		Path:          "/complete/bulk",
		Summary:       "Create a complete set of questions",
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusConflict},
	}, questionController.PostQuestionCompleteBulk)
}
