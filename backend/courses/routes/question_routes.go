package routes

import (
	"backend/courses/controllers"
	"backend/courses/repositories"
	"backend/courses/services"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"gorm.io/gorm"
)

func QuestionRoutes(
	api huma.API,
	db *gorm.DB,
	publisher services.CertificatePublisher,
	storage services.CertificateStorage,
	logger *slog.Logger,
) {
	questionRepo := repositories.NewQuestionRepository(db)
	caseRepo := repositories.NewCaseRepository(db)
	progressRepo := repositories.NewUserCaseProgressRepository(db)
	certificateService := newCertificateService(db, publisher, storage)
	questionService := services.NewQuestionService(questionRepo, caseRepo, progressRepo, certificateService, logger)
	questionController := controllers.NewQuestionController(questionService)

	questions := huma.NewGroup(api, "/modules/{moduleId}/cases/{caseId}/questions")
	questions.UseSimpleModifier(huma.OperationTags("Questions"))

	huma.Register(questions, huma.Operation{
		OperationID: "GetCurrentQuestion",
		Method:      http.MethodGet,
		Path:        "/current",
		Summary:     "Get the current question of a case",
		Description: "Returns the question the current user has to answer next. Start the case first.",
		Errors:      []int{http.StatusNotFound, http.StatusConflict},
	}, questionController.GetCurrentQuestion)

	huma.Register(questions, huma.Operation{
		OperationID: "SubmitQuestion",
		Method:      http.MethodPost,
		Path:        "/{questionId}/submit",
		Summary:     "Answer the current question",
		Description: "Answers the current question with one of its options, or with every option the trainee considers correct " +
			"for a MULTIPLE_ANSWER question. A MULTIPLE_ANSWER question is only answered correctly when exactly its correct " +
			"options are chosen; the first chosen option, by sort_index, decides what comes next. " +
			"A wrong answer fails the case immediately, " +
			"and the case has to be started again to retry it. " +
			"A correct answer leads to the next question or completes the case. " +
			"Either way, explanation holds the feedback on the answer when the chosen option has any. " +
			"Responds with 409 when the question is not the current one, and with 422 when an option does not belong " +
			"to the question or the number of options does not fit the question type.",
		Errors: []int{http.StatusNotFound, http.StatusConflict, http.StatusUnprocessableEntity},
	}, questionController.SubmitQuestion)
}
