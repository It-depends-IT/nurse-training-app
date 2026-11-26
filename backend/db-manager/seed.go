package main

import (
	"backend/shared/models"
	"backend/shared/models/enums"
	"backend/shared/password"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// seedPassword is the password of every seeded user. Only for local development.
const seedPassword = "password123"

func seed(db *gorm.DB, logger *slog.Logger) error {
	var count int64
	if err := db.Model(&models.Company{}).Count(&count).Error; err != nil {
		return fmt.Errorf("check existing data: %w", err)
	}
	if count > 0 {
		logger.Info("database already contains data, skipping seed")
		return nil
	}

	passwordHash, err := password.Hash(seedPassword)
	if err != nil {
		return fmt.Errorf("hash seed password: %w", err)
	}

	return db.Transaction(func(tx *gorm.DB) error {
		company := models.Company{
			UUID:        uuid.New(),
			Name:        ptr("Demo Hospital"),
			Description: ptr("Demo company used for local development"),
			Domain:      ptr("demo-hospital.test"),
		}
		department := models.CompanyDepartment{
			UUID:        uuid.New(),
			Name:        ptr("Emergency Department"),
			Description: ptr("Acute and emergency care"),
			CompanyUUID: company.UUID,
		}

		admin := models.User{
			UUID:         uuid.New(),
			NameFirst:    ptr("Admin"),
			NameLast:     ptr("User"),
			Email:        "admin@demo-hospital.test",
			Status:       enums.UserStatusActive,
			CompanyUUID:  company.UUID,
			PasswordHash: &passwordHash,
		}
		nurse := models.User{
			UUID:         uuid.New(),
			NameFirst:    ptr("Nina"),
			NameLast:     ptr("Nurse"),
			Email:        "nurse@demo-hospital.test",
			Status:       enums.UserStatusOnboarding,
			CompanyUUID:  company.UUID,
			PasswordHash: &passwordHash,
		}

		module := models.Module{
			UUID:               uuid.New(),
			DepartmentUUID:     department.UUID,
			Title:              ptr("Basic Life Support"),
			Description:        ptr("Recognising and responding to cardiac arrest"),
			EstimatedStudyTime: ptr(int32(45)),
			CertificateEnabled: true,
		}
		theory := models.Theory{
			UUID:               uuid.New(),
			ModuleUUID:         module.UUID,
			Name:               ptr("The chain of survival"),
			Description:        ptr("Early recognition, early CPR, early defibrillation and post-resuscitation care."),
			EstimatedStudyTime: ptr(int32(15)),
			SortIndex:          0,
		}

		bls := models.Case{
			UUID:               uuid.New(),
			ModuleUUID:         module.UUID,
			Name:               ptr("Unresponsive patient"),
			Description:        ptr("A patient collapses in the waiting room."),
			Type:               enums.CaseTypeCase,
			BackgroundText:     ptr("You find a 64-year-old man lying on the floor. He does not respond when you call him."),
			EstimatedStudyTime: ptr(int32(10)),
			SortIndex:          0,
		}
		term := models.Term{
			UUID:        uuid.New(),
			CaseUUID:    bls.UUID,
			Term:        ptr("CPR"),
			Description: ptr("Cardiopulmonary resuscitation: chest compressions combined with rescue breaths."),
		}

		q1 := models.Question{
			UUID:           uuid.New(),
			CaseUUID:       bls.UUID,
			Description:    ptr("What is your first action?"),
			Type:           enums.QuestionTypeMultipleChoice,
			OptionSortType: enums.OptionSortTypeRandom,
		}
		q2 := models.Question{
			UUID:           uuid.New(),
			CaseUUID:       bls.UUID,
			Description:    ptr("The patient is not breathing normally. Should you start chest compressions?"),
			Type:           enums.QuestionTypeTrueFalse,
			OptionSortType: enums.OptionSortTypeIndex,
		}

		options := []models.Option{
			{UUID: uuid.New(), QuestionUUID: q1.UUID, NextQuestionUUID: &q2.UUID, IsCorrect: true, Text: ptr("Check responsiveness and breathing, call for help"), SortIndex: 0},
			{UUID: uuid.New(), QuestionUUID: q1.UUID, Text: ptr("Give the patient a glass of water"), SortIndex: 1,
				Explanation: ptr("An unresponsive patient can't swallow safely and may choke. First check responsiveness and breathing, and call for help.")},
			{UUID: uuid.New(), QuestionUUID: q1.UUID, Text: ptr("Wait for a doctor to arrive"), SortIndex: 2,
				Explanation: ptr("Every minute without action lowers the chance of survival. Check responsiveness and breathing yourself and call for help.")},
			{UUID: uuid.New(), QuestionUUID: q2.UUID, EndsCase: true, IsCorrect: true, Text: ptr("True"), SortIndex: 0},
			{UUID: uuid.New(), QuestionUUID: q2.UUID, Text: ptr("False"), SortIndex: 1,
				Explanation: ptr("A patient who is unresponsive and not breathing normally is in cardiac arrest. Start chest compressions immediately.")},
		}

		var generalAdmin models.Role
		if err := tx.Where("type = ?", enums.RoleTypeGeneralAdmin).First(&generalAdmin).Error; err != nil {
			return fmt.Errorf("find general admin role: %w", err)
		}
		nurseRole := models.Role{
			UUID:        uuid.New(),
			CompanyUUID: &company.UUID,
			Name:        "Nurse",
			Description: ptr("Follows courses"),
			Type:        enums.RoleTypeCustom,
			IsDefault:   true,
		}
		nursePermissions := []models.RolePermission{
			{RoleUUID: nurseRole.UUID, Resource: enums.PermissionResourceCourses, Access: enums.PermissionAccessWrite},
		}

		startedAt := time.Now()
		deadline := startedAt.AddDate(0, 0, 14)
		progress := models.UserCaseProgress{
			UserUUID:            nurse.UUID,
			CaseUUID:            bls.UUID,
			Status:              enums.CaseStatusDoing,
			StartedAt:           &startedAt,
			Deadline:            &deadline,
			CurrentQuestionUUID: &q1.UUID,
		}

		steps := []struct {
			name  string
			value any
		}{
			{"company", &company},
			{"department", &department},
			{"users", &[]models.User{admin, nurse}},
			{"user departments", &[]models.UserDepartment{
				{UserUUID: admin.UUID, DepartmentUUID: department.UUID},
				{UserUUID: nurse.UUID, DepartmentUUID: department.UUID},
			}},
			{"roles", &nurseRole},
			{"role permissions", &nursePermissions},
			{"user roles", &[]models.UserRole{
				{UserUUID: admin.UUID, RoleUUID: generalAdmin.UUID},
				{UserUUID: nurse.UUID, RoleUUID: nurseRole.UUID},
			}},
			{"module", &module},
			{"theory", &theory},
			{"case", &bls},
			{"term", &term},
			{"questions", &[]models.Question{q1, q2}},
			{"options", &options},
			{"user case progress", &progress},
		}
		for _, step := range steps {
			if err := tx.Omit(clause.Associations).Create(step.value).Error; err != nil {
				return fmt.Errorf("create %s: %w", step.name, err)
			}
		}

		if err := tx.Model(&bls).Update("start_question_uuid", q1.UUID).Error; err != nil {
			return fmt.Errorf("set case start question: %w", err)
		}

		logger.Info("database seeded", "users", []string{admin.Email, nurse.Email}, "password", seedPassword)
		return nil
	})
}

func ptr[T any](v T) *T { return &v }
