package main

import (
	"backend/shared/models"
	"backend/shared/models/enums"
	"backend/shared/util"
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

	passwordHash, err := util.HashPassword(seedPassword)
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

		now := time.Now().UTC()
		admin := models.User{
			UUID:            uuid.New(),
			NameFirst:       ptr("Admin"),
			NameLast:        ptr("User"),
			Email:           "admin@demo-hospital.test",
			Status:          enums.UserStatusActive,
			CompanyUUID:     company.UUID,
			PasswordHash:    &passwordHash,
			EmailVerifiedAt: &now,
		}
		nurse := models.User{
			UUID:            uuid.New(),
			NameFirst:       ptr("Nina"),
			NameLast:        ptr("Nurse"),
			Email:           "nurse@demo-hospital.test",
			Status:          enums.UserStatusOnboarding,
			CompanyUUID:     company.UUID,
			PasswordHash:    &passwordHash,
			EmailVerifiedAt: &now,
		}

		module := models.Module{
			Status:                    enums.ContentStatusPublished,
			UUID:                      uuid.New(),
			DepartmentUUID:            department.UUID,
			Title:                     ptr("Basic Life Support"),
			Description:               ptr("Recognising and responding to cardiac arrest"),
			EstimatedStudyTime:        ptr(int32(45)),
			CertificateEnabled:        true,
			CertificateValidityMonths: ptr(int32(12)),
		}
		theory := models.Theory{
			Status:             enums.ContentStatusPublished,
			UUID:               uuid.New(),
			ModuleUUID:         module.UUID,
			Name:               ptr("The chain of survival"),
			Description:        ptr("Early recognition, early CPR, early defibrillation and post-resuscitation care."),
			EstimatedStudyTime: ptr(int32(15)),
			SortIndex:          0,
		}

		bls := models.Case{
			Status:             enums.ContentStatusPublished,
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
			{UUID: uuid.New(), QuestionUUID: q1.UUID, NextQuestionUUID: &q2.UUID, IsCorrect: true, Text: ptr("Check responsiveness and breathing, call for help"), SortIndex: 0,
				Explanation: ptr("Correct! Knowing whether the patient responds and breathes tells you what to do next, and help is already on its way.")},
			{UUID: uuid.New(), QuestionUUID: q1.UUID, Text: ptr("Give the patient a glass of water"), SortIndex: 1,
				Explanation: ptr("An unresponsive patient can't swallow safely and may choke. First check responsiveness and breathing, and call for help.")},
			{UUID: uuid.New(), QuestionUUID: q1.UUID, Text: ptr("Wait for a doctor to arrive"), SortIndex: 2,
				Explanation: ptr("Every minute without action lowers the chance of survival. Check responsiveness and breathing yourself and call for help.")},
			{UUID: uuid.New(), QuestionUUID: q2.UUID, EndsCase: true, IsCorrect: true, Text: ptr("True"), SortIndex: 0,
				Explanation: ptr("Correct! Starting chest compressions immediately gives the patient the best chance of survival.")},
			{UUID: uuid.New(), QuestionUUID: q2.UUID, Text: ptr("False"), SortIndex: 1,
				Explanation: ptr("A patient who is unresponsive and not breathing normally is in cardiac arrest. Start chest compressions immediately.")},
		}

		// Postpartum haemorrhage case from the "Inwerken kraamafdeling" design.
		maternity := models.CompanyDepartment{
			UUID:        uuid.New(),
			Name:        ptr("Kraamafdeling"),
			Description: ptr("Zorg voor moeder en kind na de bevalling"),
			CompanyUUID: company.UUID,
		}
		onboarding := models.Module{
			Status:             enums.ContentStatusPublished,
			UUID:               uuid.New(),
			DepartmentUUID:     maternity.UUID,
			Title:              ptr("Inwerken kraamafdeling"),
			Description:        ptr("Inwerkprogramma voor nieuwe verpleegkundigen op de kraamafdeling"),
			EstimatedStudyTime: ptr(int32(30)),
			CertificateEnabled: true,
		}
		pphTheory := models.Theory{
			Status:             enums.ContentStatusPublished,
			UUID:               uuid.New(),
			ModuleUUID:         onboarding.UUID,
			Name:               ptr("Haemorrhagia postpartum"),
			Description:        ptr("Bloedverlies na de bevalling. In Nederland wordt dit pas een 'fluxus' genoemd bij meer dan 1000cc bloedverlies binnen 24 uur. Volgens de WHO is dit al bij meer dan 500cc binnen 24 uur."),
			EstimatedStudyTime: ptr(int32(10)),
			SortIndex:          0,
		}

		pph := models.Case{
			Status:             enums.ContentStatusPublished,
			UUID:               uuid.New(),
			ModuleUUID:         onboarding.UUID,
			Name:               ptr("Haemorrhagia postpartum"),
			Description:        ptr("Mw C vloeit na haar bevalling."),
			Type:               enums.CaseTypeCase,
			BackgroundText:     ptr("Dit is mw C. Zij is 6 uur geleden bevallen van een zoon, Jesse, met een termijn van 40 weken en 3 dagen middels een spontane bevalling. Dit is haar tweede kindje en ze heeft ooit een miskraam gehad (G3P2). Mw C heeft verder geen bijzonderheden in haar voorgeschiedenis. Door niet vorderende uitdrijving (NVU) heeft zij tijdens huidige bevalling een episiotomie gehad. In het bevallingsverslag lees je dat de placenta compleet was. Zij had 800cc bloedverlies rond de bevalling."),
			EstimatedStudyTime: ptr(int32(10)),
			SortIndex:          0,
		}
		episiotomy := models.Term{
			UUID:        uuid.New(),
			CaseUUID:    pph.UUID,
			Term:        ptr("Episiotomie"),
			Description: ptr("Ook wel een 'knip' genoemd. Waarbij het perineum wordt ingeknipt om grote rupturen te voorkomen, zoals een totaalruptuur (3a/3b) waarbij de kringspier scheurt."),
		}

		fluxus := models.Question{
			UUID:           uuid.New(),
			CaseUUID:       pph.UUID,
			Description:    ptr("Heeft mw C een fluxus gehad?"),
			Type:           enums.QuestionTypeTrueFalse,
			OptionSortType: enums.OptionSortTypeIndex,
		}
		bleeding := models.Question{
			UUID:           uuid.New(),
			CaseUUID:       pph.UUID,
			Description:    ptr("Mw C belt. Als je de kamer binnenloopt zie je haar wat bleek in bed liggen. Ze geeft aan dat ze wat warms voelt tussen haar benen. Je trekt de dekens aan de kant en ziet veel bloed liggen. Je ziet dat mw nog actief aan het vloeien is. Wat doe je?"),
			Type:           enums.QuestionTypeMultipleChoice,
			OptionSortType: enums.OptionSortTypeIndex,
		}
		massage := models.Question{
			UUID:           uuid.New(),
			CaseUUID:       pph.UUID,
			Description:    ptr("Je wil een uterusmassage geven. Welke positie met de hand(en) neem je aan?"),
			Type:           enums.QuestionTypeImage,
			OptionSortType: enums.OptionSortTypeIndex,
		}
		afterMassage := models.Question{
			UUID:           uuid.New(),
			CaseUUID:       pph.UUID,
			Description:    ptr("De uterusmassage heeft gewerkt! Het vloeien neemt wat af. De spanning is van de situatie af. Wat doe je nu? Let op: er zijn meerdere antwoorden juist."),
			Type:           enums.QuestionTypeMultipleAnswer,
			OptionSortType: enums.OptionSortTypeIndex,
		}
		slowControls := models.Question{
			UUID:           uuid.New(),
			CaseUUID:       pph.UUID,
			Description:    ptr("Je doet de controles, maar het duurt toch wel lang voordat de bloeddruk klaar is. Mw is tegelijkertijd nog steeds aan het vloeien en wordt steeds bleker. Haar hartslag is 122/min. Wat doe je?"),
			Type:           enums.QuestionTypeMultipleChoice,
			OptionSortType: enums.OptionSortTypeIndex,
		}

		fluxusExplanation := ptr("In Nederland wordt het bloedverlies pas gecategoriseerd als 'fluxus' bij >1000cc/24uur. Volgens de WHO is dit al bij >500cc/24uur. Mw C had 800cc bloedverlies.")
		callForHelp := ptr("Super! Dit is in dit geval inderdaad de juiste keuze. Bij twijfel moet je altijd op de assistentiebel drukken. Wanneer er meer handen en ogen op de situatie zijn, kunnen anderen de controles voor je doen, meedenken en eventueel een arts bellen. Hierdoor verloopt de situatie een stuk efficiënter en kan verdere verslechtering of zelfs een kritische toestand van de patiënt voorkomen worden.")
		aloneOnThePhone := ptr("Terwijl je belt sta je er alleen voor en blijft mw C vloeien. Het belangrijkste in zo'n situatie is meer handen en ogen op de situatie krijgen: druk op de assistentiebel.")
		massageCorrect := ptr("Correct! Het bloeden is minder geworden en je voelt de uterus goed gecontraheerd.")
		massageWrong := ptr("Bij deze positie masseer je de uterus niet goed en blijft mw C vloeien. Leg beide handen plat bovenop de buik, op de fundus uteri.")

		pphOptions := []models.Option{
			{UUID: uuid.New(), QuestionUUID: fluxus.UUID, Text: ptr("Ja"), SortIndex: 0, Explanation: fluxusExplanation},
			{UUID: uuid.New(), QuestionUUID: fluxus.UUID, NextQuestionUUID: &bleeding.UUID, IsCorrect: true, Text: ptr("Nee"), SortIndex: 1, Explanation: fluxusExplanation},

			{UUID: uuid.New(), QuestionUUID: bleeding.UUID, NextQuestionUUID: &massage.UUID, IsCorrect: true, Text: ptr("Je geeft uterusmassage en wacht 10 seconden om te kijken of het stopt."), SortIndex: 0},
			{UUID: uuid.New(), QuestionUUID: bleeding.UUID, NextQuestionUUID: &slowControls.UUID, IsCorrect: true, Text: ptr("Je gaat de controles doen."), SortIndex: 1},
			{UUID: uuid.New(), QuestionUUID: bleeding.UUID, EndsCase: true, IsCorrect: true, Text: ptr("Je drukt op de assistentiebel."), SortIndex: 2, Explanation: callForHelp},
			{UUID: uuid.New(), QuestionUUID: bleeding.UUID, Text: ptr("Je belt de verloskundige."), SortIndex: 3, Explanation: aloneOnThePhone},

			{UUID: uuid.New(), QuestionUUID: massage.UUID, NextQuestionUUID: &afterMassage.UUID, IsCorrect: true, Text: ptr("Beide handen plat bovenop de buik, op de fundus uteri"), SortIndex: 0, Explanation: massageCorrect},
			{UUID: uuid.New(), QuestionUUID: massage.UUID, Text: ptr("Beide handen laag op de onderbuik, net boven het schaambeen"), SortIndex: 1, Explanation: massageWrong},
			{UUID: uuid.New(), QuestionUUID: massage.UUID, Text: ptr("Beide handen in een kom rond de navel"), SortIndex: 2, Explanation: massageWrong},

			{UUID: uuid.New(), QuestionUUID: afterMassage.UUID, Text: ptr("Je sluit het infuus van mw aan en geeft extra vocht."), SortIndex: 0,
				Explanation: ptr("Extra vocht geef je alleen in overleg met de verloskundige of arts. Doe eerst de controles, meet het bloedverlies en bel de verloskundige.")},
			{UUID: uuid.New(), QuestionUUID: afterMassage.UUID, EndsCase: true, IsCorrect: true, Text: ptr("Je gaat de controles doen."), SortIndex: 1},
			{UUID: uuid.New(), QuestionUUID: afterMassage.UUID, EndsCase: true, IsCorrect: true, Text: ptr("Je weegt het matje onder mw om bloedverlies te meten."), SortIndex: 2},
			{UUID: uuid.New(), QuestionUUID: afterMassage.UUID, EndsCase: true, IsCorrect: true, Text: ptr("Je belt de verloskundige."), SortIndex: 3},

			{UUID: uuid.New(), QuestionUUID: slowControls.UUID, Text: ptr("Je wacht nog even tot de bloeddruk klaar is, die informatie is nodig indien een arts komt."), SortIndex: 0,
				Explanation: ptr("Helaas! Mw is nu al minutenlang aan het vloeien zonder interventie. Voordat er nu een interventie ingezet kan worden en mw bijvoorbeeld op de OK ligt, is zij in kritische toestand gekomen. Het belangrijkste in zo'n situatie is meer handen en ogen op de situatie krijgen. Probeer het scenario opnieuw!")},
			{UUID: uuid.New(), QuestionUUID: slowControls.UUID, EndsCase: true, IsCorrect: true, Text: ptr("Je drukt toch op de assistentiebel."), SortIndex: 1, Explanation: callForHelp},
			{UUID: uuid.New(), QuestionUUID: slowControls.UUID, Text: ptr("Je belt toch de verloskundige."), SortIndex: 2, Explanation: aloneOnThePhone},
		}

		allOptions := append(options, pphOptions...)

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
			{"departments", &[]models.CompanyDepartment{department, maternity}},
			{"users", &[]models.User{admin, nurse}},
			{"user departments", &[]models.UserDepartment{
				{UserUUID: admin.UUID, DepartmentUUID: department.UUID},
				{UserUUID: nurse.UUID, DepartmentUUID: department.UUID},
				{UserUUID: admin.UUID, DepartmentUUID: maternity.UUID},
				{UserUUID: nurse.UUID, DepartmentUUID: maternity.UUID},
			}},
			{"roles", &nurseRole},
			{"user roles", &[]models.UserRole{
				{UserUUID: admin.UUID, RoleUUID: generalAdmin.UUID},
				{UserUUID: nurse.UUID, RoleUUID: nurseRole.UUID},
			}},
			{"modules", &[]models.Module{module, onboarding}},
			{"theories", &[]models.Theory{theory, pphTheory}},
			{"cases", &[]models.Case{bls, pph}},
			{"terms", &[]models.Term{term, episiotomy}},
			{"questions", &[]models.Question{q1, q2, fluxus, bleeding, massage, afterMassage, slowControls}},
			{"options", &allOptions},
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
		if err := tx.Model(&pph).Update("start_question_uuid", fluxus.UUID).Error; err != nil {
			return fmt.Errorf("set case start question: %w", err)
		}

		logger.Info("database seeded", "users", []string{admin.Email, nurse.Email}, "password", seedPassword)
		return nil
	})
}

func ptr[T any](v T) *T { return &v }
