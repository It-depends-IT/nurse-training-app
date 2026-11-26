package controllers

import (
	"backend/courses/services"
	"backend/shared/models"
	"context"
	"mime"

	"github.com/google/uuid"
)

type CertificateIDInput struct {
	CertificateID uuid.UUID `path:"certificateId" doc:"Certificate UUID"`
}

type CertificateFileOutput struct {
	ContentType        string `header:"Content-Type"`
	ContentDisposition string `header:"Content-Disposition"`
	Body               []byte
}

type CertificateController struct {
	Service *services.CertificateService
}

func NewCertificateController(service *services.CertificateService) *CertificateController {
	return &CertificateController{
		Service: service,
	}
}

func (ctrl *CertificateController) GetCertificates(ctx context.Context, _ *struct{}) (*Output[[]models.ModuleCertificate], error) {
	userId, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}

	certificates, err := ctrl.Service.GetCertificates(userId)
	if err != nil {
		return nil, apiError(err, "certificate")
	}

	return output(certificates), nil
}

func (ctrl *CertificateController) GetCertificate(ctx context.Context, in *CertificateIDInput) (*Output[models.ModuleCertificate], error) {
	userId, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}

	certificate, err := ctrl.Service.GetCertificate(userId, in.CertificateID)
	if err != nil {
		return nil, apiError(err, "certificate")
	}

	return output(certificate), nil
}

func (ctrl *CertificateController) DownloadCertificate(ctx context.Context, in *CertificateIDInput) (*CertificateFileOutput, error) {
	userId, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}

	file, err := ctrl.Service.GetCertificateFile(ctx, userId, in.CertificateID)
	if err != nil {
		return nil, apiError(err, "certificate")
	}

	return &CertificateFileOutput{
		ContentType:        file.ContentType,
		ContentDisposition: mime.FormatMediaType("inline", map[string]string{"filename": file.Filename}),
		Body:               file.Data,
	}, nil
}
