package repositories

import (
	"backend/cms/dto"
	"backend/shared/models"
	"backend/shared/models/enums"
	"backend/shared/rbac"
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type CaseContent struct {
	Questions []models.Question
	Options   []models.Option
	Terms     []models.Term
}

type CaseRepository struct {
	DB *gorm.DB
}

func NewCaseRepository(db *gorm.DB) *CaseRepository {
	return &CaseRepository{
		DB: db,
	}
}

func (repo *CaseRepository) scoped(db *gorm.DB, permissions rbac.Permissions) *gorm.DB {
	return inCompany(db, permissions, "module_uuid", moduleUUIDs)
}

func (repo *CaseRepository) checkReferences(db *gorm.DB, permissions rbac.Permissions, caseModel *models.Case) error {
	return checkInCompany(db, permissions,
		ref(moduleUUIDs, &caseModel.ModuleUUID),
		ref(questionUUIDs, caseModel.StartQuestionUUID),
	)
}

func (repo *CaseRepository) embedded(db *gorm.DB, permissions rbac.Permissions) *gorm.DB {
	return withRelations(repo.scoped(db, permissions), permissions,
		related("Module", moduleUUIDs, enums.PermissionResourceModules),
		related("StartQuestion", questionUUIDs, enums.PermissionResourceQuestions),
	)
}

func (repo *CaseRepository) GetCases(permissions rbac.Permissions, params *dto.GetCasesParams) ([]models.Case, error) {
	cases := make([]models.Case, 0)

	query := repo.embedded(filterStatus(repo.DB, params.Status), permissions)
	query = filterUUID(query, "module_uuid", params.ModuleUUID)

	if params.Type != nil {
		query = query.Where("type = ?", *params.Type)
	}

	// Default sorting
	sortColumn := "sort_index"
	sortOrder := "asc"

	if params.SortBy != "" {
		switch params.SortBy {
		case "name":
			sortColumn = "name"
		case "estimated_study_time":
			sortColumn = "estimated_study_time"
		case "sort_index":
			sortColumn = "sort_index"
		}
	}

	if params.SortOrder != "" {
		if params.SortOrder == "desc" {
			sortOrder = "desc"
		} else {
			sortOrder = "asc"
		}
	}

	err := query.Order(sortColumn + " " + sortOrder).
		Find(&cases).Error

	return cases, err
}

func (repo *CaseRepository) GetCase(permissions rbac.Permissions, id uuid.UUID) (models.Case, error) {
	var caseModel models.Case

	err := repo.embedded(repo.DB, permissions).First(&caseModel, "uuid = ?", id).Error

	return caseModel, err
}

func (repo *CaseRepository) StartQuestionInCase(caseModel *models.Case) (bool, error) {
	if caseModel.StartQuestionUUID == nil {
		return true, nil
	}

	return questionInCase(repo.DB, *caseModel.StartQuestionUUID, caseModel.UUID)
}

func (repo *CaseRepository) CreateCase(ctx context.Context, permissions rbac.Permissions, caseModel *models.Case) error {
	return repo.CreateCaseWithTx(repo.DB.WithContext(ctx), permissions, caseModel)
}

func (repo *CaseRepository) CreateCaseWithTx(tx *gorm.DB, permissions rbac.Permissions, caseModel *models.Case) error {
	if err := repo.checkReferences(tx, permissions, caseModel); err != nil {
		return err
	}

	return tx.Create(caseModel).Error
}

func (repo *CaseRepository) UpdateCase(ctx context.Context, permissions rbac.Permissions, caseModel *models.Case) error {
	return repo.UpdateCaseWithTx(repo.DB.WithContext(ctx), permissions, caseModel)
}

func (repo *CaseRepository) UpdateCaseWithTx(tx *gorm.DB, permissions rbac.Permissions, caseModel *models.Case) error {
	if err := repo.checkReferences(tx, permissions, caseModel); err != nil {
		return err
	}

	return updateContent(repo.scoped(tx, permissions), caseModel, caseModel.Status)
}

func (repo *CaseRepository) DeleteCase(ctx context.Context, permissions rbac.Permissions, id uuid.UUID) error {
	return deleteWhere(repo.scoped(repo.DB.WithContext(ctx), permissions), &models.Case{}, "uuid = ?", id)
}

// LockCase makes other complete updates of the case wait until the transaction ends.
func (repo *CaseRepository) LockCase(tx *gorm.DB, permissions rbac.Permissions, id uuid.UUID) error {
	var caseModel models.Case

	return repo.scoped(tx, permissions).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		First(&caseModel, "uuid = ?", id).Error
}

func (repo *CaseRepository) GetCaseContent(db *gorm.DB, id uuid.UUID) (CaseContent, error) {
	var content CaseContent

	if err := db.Where("case_uuid = ?", id).Order("uuid").Find(&content.Questions).Error; err != nil {
		return CaseContent{}, err
	}

	err := db.Where("question_uuid IN (?)", caseQuestionUUIDs(db, id)).
		Order("sort_index").
		Order("uuid").
		Find(&content.Options).Error
	if err != nil {
		return CaseContent{}, err
	}

	err = db.Where("case_uuid = ?", id).Order("term").Order("uuid").Find(&content.Terms).Error

	return content, err
}

// UpdateCaseCompleteWithTx Atomic update
func (repo *CaseRepository) UpdateCaseCompleteWithTx(tx *gorm.DB, permissions rbac.Permissions, caseModel *models.Case, content CaseContent) error {
	images := make([]reference, 0, len(content.Questions)+len(content.Options))
	questionIds := make([]uuid.UUID, 0, len(content.Questions))
	optionIds := make([]uuid.UUID, 0, len(content.Options))
	termIds := make([]uuid.UUID, 0, len(content.Terms))
	for i := range content.Questions {
		questionIds = append(questionIds, content.Questions[i].UUID)
		images = append(images, ref(assetUUIDs, content.Questions[i].ImageUUID))
	}
	for i := range content.Options {
		optionIds = append(optionIds, content.Options[i].UUID)
		images = append(images, ref(assetUUIDs, content.Options[i].ImageUUID))
	}
	for i := range content.Terms {
		termIds = append(termIds, content.Terms[i].UUID)
	}

	if err := checkInCompany(tx, permissions, images...); err != nil {
		return err
	}

	if err := upsertAll(tx, content.Questions); err != nil {
		return err
	}
	if err := upsertAll(tx, content.Options); err != nil {
		return err
	}
	if err := upsertAll(tx, content.Terms); err != nil {
		return err
	}
	if err := repo.UpdateCaseWithTx(tx, permissions, caseModel); err != nil {
		return err
	}

	options := tx.Where("question_uuid IN (?)", caseQuestionUUIDs(tx, caseModel.UUID))
	if err := deleteOthers(options, &models.Option{}, optionIds); err != nil {
		return err
	}
	if err := deleteOthers(tx.Where("case_uuid = ?", caseModel.UUID), &models.Question{}, questionIds); err != nil {
		return err
	}
	return deleteOthers(tx.Where("case_uuid = ?", caseModel.UUID), &models.Term{}, termIds)
}

func caseQuestionUUIDs(db *gorm.DB, caseId uuid.UUID) *gorm.DB {
	return newDB(db).Model(&models.Question{}).Select("uuid").Where("case_uuid = ?", caseId)
}
