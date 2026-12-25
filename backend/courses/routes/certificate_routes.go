package routes

import (
	"backend/courses/controllers"
	"backend/courses/repositories"
	"backend/courses/services"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"gorm.io/gorm"
)

func CertificateRoutes(api huma.API, db *gorm.DB, publisher services.CertificatePublisher, storage services.CertificateStorage) {
	certificateService := newCertificateService(db, publisher, storage)
	certificateController := controllers.NewCertificateController(certificateService)

	certificates := huma.NewGroup(api, "/certificates")
	certificates.UseSimpleModifier(huma.OperationTags("Certificates"))

	huma.Register(certificates, huma.Operation{
		OperationID: "GetCertificates",
		Method:      http.MethodGet,
		Path:        "",
		Summary:     "List the current user's certificates",
		Description: "Certificates are issued when the user completes every case of a module that has certificate_enabled. " +
			"expires_at is null when the certificate doesn't expire. Once it has expired, the cases of the module go back to NOT_STARTED within a minute, and passing them all again issues a new certificate. The expired one stays listed and downloadable, with renewed_at set. " +
			"Newest first, each with its module. asset_uuid is null until the PDF has been generated.",
	}, certificateController.GetCertificates)

	huma.Register(certificates, huma.Operation{
		OperationID: "GetCertificate",
		Method:      http.MethodGet,
		Path:        "/{certificateId}",
		Summary:     "Get a certificate of the current user",
		Errors:      []int{http.StatusNotFound},
	}, certificateController.GetCertificate)

	huma.Register(certificates, huma.Operation{
		OperationID: "DownloadCertificate",
		Method:      http.MethodGet,
		Path:        "/{certificateId}/download",
		Summary:     "Download a certificate as PDF",
		Description: "Responds with 409 while the certificate is still being generated, " +
			"and with 503 while file storage is unavailable.",
		Responses: map[string]*huma.Response{
			"200": {
				Description: "The certificate PDF",
				Content: map[string]*huma.MediaType{
					"application/pdf": {Schema: &huma.Schema{Type: huma.TypeString, Format: "binary"}},
				},
			},
		},
		Errors: []int{http.StatusNotFound, http.StatusConflict, http.StatusServiceUnavailable},
	}, certificateController.DownloadCertificate)
}

func newCertificateService(db *gorm.DB, publisher services.CertificatePublisher, storage services.CertificateStorage) *services.CertificateService {
	certificateRepo := repositories.NewCertificateRepository(db)
	moduleRepo := repositories.NewModuleRepository(db)

	return services.NewCertificateService(certificateRepo, moduleRepo, publisher, storage)
}
