package main

import (
	"context"
	"time"

	"sportbook/internal/domain"
	"sportbook/internal/service"
	"sportbook/internal/store"
)

func ptr[T any](v T) *T { return &v }

// seed fills an empty database with demo data.
func seed(ctx context.Context, db *store.Store, auth *service.Auth) error {
	n, err := db.CountUsers(ctx)
	if err != nil || n > 0 {
		return err
	}
	if _, _, err := auth.Register(ctx, "client@sportbook.local", "client123", "Олена Коваль", "+380501112233"); err != nil {
		return err
	}
	admin, _, err := auth.Register(ctx, "admin@sportbook.local", "admin123", "Адміністратор", "")
	if err != nil {
		return err
	}
	if err := db.SetRole(ctx, admin.ID, domain.RoleAdmin); err != nil {
		return err
	}

	halls := []domain.Hall{
		{Name: "Центральний спорткомплекс", Address: "вул. Городоцька, 100, Львів", Description: "Великий універсальний зал і басейн 25 м.", Capacity: 40},
		{Name: "Фітнес-студія «Пульс»", Address: "просп. Червоної Калини, 12, Львів", Description: "Світла студія для йоги та групових занять.", Capacity: 20},
		{Name: "Футбольна арена", Address: "вул. Наукова, 7, Львів", Description: "Зал зі штучним покриттям для міні-футболу.", Capacity: 14},
	}
	for i := range halls {
		if halls[i], err = db.CreateHall(ctx, halls[i]); err != nil {
			return err
		}
	}
	trainers := []domain.Trainer{
		{Name: "Андрій Мельник", Bio: "Майстер спорту з плавання, 12 років досвіду."},
		{Name: "Ірина Савчук", Bio: "Сертифікований інструктор з йоги та пілатесу."},
		{Name: "Максим Бойко", Bio: "Тренер з футболу, ліцензія UEFA B."},
	}
	for i := range trainers {
		if trainers[i], err = db.CreateTrainer(ctx, trainers[i]); err != nil {
			return err
		}
	}
	sections := []domain.Section{
		{Name: "Плавання для початківців", Sport: "swimming", Level: "beginner", AgeGroup: "adults", Description: "Постановка техніки, дихання, впевненість у воді.", HallID: halls[0].ID, TrainerID: &trainers[0].ID, Price: 250},
		{Name: "Плавання: професіонали", Sport: "swimming", Level: "advanced", AgeGroup: "adults", Description: "Витривалість і швидкість.", HallID: halls[0].ID, TrainerID: &trainers[0].ID, Price: 300},
		{Name: "Дитяче плавання", Sport: "swimming", Level: "beginner", AgeGroup: "kids", Description: "Заняття у малих групах.", HallID: halls[0].ID, TrainerID: &trainers[0].ID, Price: 200},
		{Name: "Ранкова йога", Sport: "yoga", Level: "beginner", AgeGroup: "adults", Description: "М'який старт дня: розтяжка і дихання.", HallID: halls[1].ID, TrainerID: &trainers[1].ID, Price: 180},
		{Name: "Вінʼяса-флоу", Sport: "yoga", Level: "intermediate", AgeGroup: "adults", Description: "Динамічна практика.", HallID: halls[1].ID, TrainerID: &trainers[1].ID, Price: 220},
		{Name: "Фітнес-мікс", Sport: "fitness", Level: "intermediate", AgeGroup: "adults", Description: "Кардіо і силові у форматі кругової тренування.", HallID: halls[1].ID, TrainerID: &trainers[1].ID, Price: 200},
		{Name: "Футбол для дітей", Sport: "football", Level: "beginner", AgeGroup: "kids", Description: "Основи техніки та командна гра.", HallID: halls[2].ID, TrainerID: &trainers[2].ID, Price: 150},
		{Name: "Міні-футбол", Sport: "football", Level: "intermediate", AgeGroup: "adults", Description: "Вечірні матчі 5x5.", HallID: halls[2].ID, TrainerID: &trainers[2].ID, Price: 160},
	}
	for i := range sections {
		if sections[i], err = db.CreateSection(ctx, sections[i]); err != nil {
			return err
		}
	}

	now := time.Now()
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	for d := 1; d <= 14; d++ {
		for i, s := range sections {
			start := day.AddDate(0, 0, d).Add(time.Duration(8+(i%5)*2) * time.Hour)
			if _, err := db.CreateSession(ctx, domain.Session{
				Kind: domain.KindSection, SectionID: &s.ID, HallID: s.HallID, Title: s.Name,
				StartsAt: start, EndsAt: start.Add(time.Hour), Capacity: 8 + (i%3)*4, Price: s.Price,
				IsPool: s.Sport == "swimming",
			}); err != nil {
				return err
			}
		}
		start := day.AddDate(0, 0, d).Add(19 * time.Hour)
		if _, err := db.CreateSession(ctx, domain.Session{
			Kind: domain.KindHall, HallID: halls[2].ID, Title: "Оренда футбольного залу",
			StartsAt: start, EndsAt: start.Add(time.Hour), Capacity: 1, Price: 900,
		}); err != nil {
			return err
		}
	}
	_, err = db.CreatePromotion(ctx, domain.Promotion{Title: "Зимовий старт", Percent: 10, Active: true})
	return err
}
