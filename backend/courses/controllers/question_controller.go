package controllers

import (
	"backend/courses/services"
	"backend/shared/models"
	"backend/shared/models/enums"
	"context"

	"github.com/google/uuid"
)

type QuestionIDInput struct {
	ModuleID   uuid.UUID `path:"moduleId" doc:"Module UUID"`
	CaseID     uuid.UUID `path:"caseId" doc:"Case UUID"`
	QuestionID uuid.UUID `path:"questionId" doc:"Question UUID"`
}

type SubmitQuestionRequest struct {
	OptionUUID  uuid.UUID   `json:"option_uuid,omitempty" required:"false" doc:"The chosen option. Use this or option_uuids."`
	OptionUUIDs []uuid.UUID `json:"option_uuids,omitempty" required:"false" doc:"The chosen options. A MULTIPLE_ANSWER question takes any number of options; every other question takes exactly one."`
}

func (req SubmitQuestionRequest) chosenOptions() []uuid.UUID {
	if req.OptionUUID == uuid.Nil {
		return req.OptionUUIDs
	}
	return append([]uuid.UUID{req.OptionUUID}, req.OptionUUIDs...)
}

type SubmitQuestionInput struct {
	QuestionIDInput
	Body SubmitQuestionRequest
}

type OptionResponse struct {
	UUID  uuid.UUID     `json:"uuid"`
	Text  *string       `json:"text"`
	Image *models.Asset `json:"image,omitempty" doc:"Image of the option. Absent when the option has no image."`
}

type QuestionResponse struct {
	UUID        uuid.UUID          `json:"uuid"`
	CaseUUID    uuid.UUID          `json:"case_uuid"`
	Description *string            `json:"description"`
	Image       *models.Asset      `json:"image,omitempty" doc:"Image shown with the question. Any question type can have one. Absent when the question has no image."`
	Type        enums.QuestionType `json:"type"`
	Options     []OptionResponse   `json:"options" doc:"In display order: by sort_index, or shuffled when the question's option_sort_type is RANDOM"`
}

type SubmitQuestionResponse struct {
	Progress     models.UserCaseProgress `json:"progress"`
	NextQuestion *QuestionResponse       `json:"next_question,omitempty" doc:"The question to answer next. Absent once the case is completed."`
	Correct      *bool                   `json:"correct,omitempty" doc:"Whether the answer that completed the case was correct. Only present when the case is completed; a wrong answer always completes it."`
	Explanation  *string                 `json:"explanation,omitempty" doc:"Feedback on the answer: why it was right or wrong. Also present when the case continues, which means the answer was right. For a right answer it is the explanation of the first chosen option that has one, and for a wrong answer that of the first wrongly chosen option, or for a MULTIPLE_ANSWER question the first missed correct option. Absent when none has an explanation."`
}

func questionResponse(result services.QuestionWithOptions) QuestionResponse {
	options := make([]OptionResponse, len(result.Options))
	for i, option := range result.Options {
		options[i] = OptionResponse{
			UUID:  option.UUID,
			Text:  option.Text,
			Image: option.Image,
		}
	}

	return QuestionResponse{
		UUID:        result.Question.UUID,
		CaseUUID:    result.Question.CaseUUID,
		Description: result.Question.Description,
		Image:       result.Question.Image,
		Type:        result.Question.Type,
		Options:     options,
	}
}

type QuestionController struct {
	Service *services.QuestionService
}

func NewQuestionController(service *services.QuestionService) *QuestionController {
	return &QuestionController{
		Service: service,
	}
}

func (ctrl *QuestionController) GetCurrentQuestion(ctx context.Context, in *CaseIDInput) (*Output[QuestionResponse], error) {
	userId, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}

	question, err := ctrl.Service.GetCurrentQuestion(userId, in.ModuleID, in.CaseID)
	if err != nil {
		return nil, apiError(err, "case")
	}

	return output(questionResponse(question)), nil
}

func (ctrl *QuestionController) SubmitQuestion(ctx context.Context, in *SubmitQuestionInput) (*Output[SubmitQuestionResponse], error) {
	userId, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}

	result, err := ctrl.Service.SubmitQuestion(ctx, userId, in.ModuleID, in.CaseID, in.QuestionID, in.Body.chosenOptions())
	if err != nil {
		return nil, apiError(err, "case")
	}

	response := SubmitQuestionResponse{
		Progress:    result.Progress,
		Correct:     result.Correct,
		Explanation: result.Explanation,
	}
	if result.NextQuestion != nil {
		next := questionResponse(*result.NextQuestion)
		response.NextQuestion = &next
	}

	return output(response), nil
}
