package controllers

import (
	"backend/cms/services"
	"backend/shared/models"
	"context"

	"github.com/google/uuid"
)

type OptionInput struct {
	QuestionUUID     uuid.UUID  `json:"question_uuid"`
	NextQuestionUUID *uuid.UUID `json:"next_question_uuid,omitempty" nullable:"true" doc:"Question that follows when this correct option is chosen. Ignored for incorrect options."`
	EndsCase         bool       `json:"ends_case,omitempty" doc:"Choosing this correct option completes the case. Incorrect options always end the case."`
	IsCorrect        bool       `json:"is_correct" doc:"Whether this option is a correct answer. Choosing an incorrect option ends the case immediately."`
	Explanation      *string    `json:"explanation,omitempty" nullable:"true" doc:"Shown to the user when they choose this incorrect option, explaining why it is wrong"`
	Text             *string    `json:"text,omitempty" nullable:"true"`
	ImageUUID        *uuid.UUID `json:"image_uuid,omitempty" nullable:"true"`
	SortIndex        int32      `json:"sort_index"`
}

func (in OptionInput) model(id uuid.UUID) models.Option {
	return models.Option{
		UUID:             id,
		QuestionUUID:     in.QuestionUUID,
		NextQuestionUUID: in.NextQuestionUUID,
		EndsCase:         in.EndsCase,
		IsCorrect:        in.IsCorrect,
		Explanation:      in.Explanation,
		Text:             in.Text,
		ImageUUID:        in.ImageUUID,
		SortIndex:        in.SortIndex,
	}
}

type OptionController struct {
	Service *services.OptionService
}

func NewOptionController(service *services.OptionService) *OptionController {
	return &OptionController{
		Service: service,
	}
}

func (ctrl *OptionController) GetOptions(ctx context.Context, _ *struct{}) (*Output[[]models.Option], error) {
	options, err := ctrl.Service.GetOptions(permissions(ctx))
	if err != nil {
		return nil, dbError(err, "option")
	}

	return output(options), nil
}

func (ctrl *OptionController) GetOption(ctx context.Context, in *IDInput) (*Output[models.Option], error) {
	option, err := ctrl.Service.GetOption(permissions(ctx), in.ID)
	if err != nil {
		return nil, dbError(err, "option")
	}

	return output(option), nil
}

func (ctrl *OptionController) PostOption(ctx context.Context, in *BodyInput[OptionInput]) (*Output[models.Option], error) {
	option := in.Body.model(uuid.Nil)

	if err := ctrl.Service.CreateOption(permissions(ctx), &option); err != nil {
		return nil, dbError(err, "option")
	}

	return output(option), nil
}

func (ctrl *OptionController) UpdateOption(ctx context.Context, in *IDBodyInput[OptionInput]) (*Output[models.Option], error) {
	option := in.Body.model(in.ID)

	if err := ctrl.Service.UpdateOption(permissions(ctx), &option); err != nil {
		return nil, dbError(err, "option")
	}

	return ctrl.GetOption(ctx, &IDInput{ID: in.ID})
}

func (ctrl *OptionController) DeleteOption(ctx context.Context, in *IDInput) (*struct{}, error) {
	if err := ctrl.Service.DeleteOption(permissions(ctx), in.ID); err != nil {
		return nil, dbError(err, "option")
	}

	return nil, nil
}
