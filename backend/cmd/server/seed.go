package main

import (
	"context"
	"math"
	"time"

	"sportbook/internal/domain"
	"sportbook/internal/service"
	"sportbook/internal/store"
)

type tierDef struct {
	name, perks string
	mult        float64
}

// tiers builds four tiers for an item; perks differ for every hall and section.
func tiers(perks [4]string) []tierDef {
	return []tierDef{
		{"Базовий", perks[0], 1}, {"Стандарт", perks[1], 1.25}, {"Преміум", perks[2], 1.6}, {"VIP", perks[3], 2.4},
	}
}

type planDef struct {
	name, kind string
	price      float64
	days, pct  int
}

// plans differ for every hall and section: price, duration and discount are set by the place itself.
var plans = map[string][]planDef{
	"Центральний спорткомплекс": {{"Місяць оренди", "monthly", 4500, 30, 30}, {"Корпоративний на квартал", "corporate", 11000, 90, 40}},
	"Фітнес-студія «Пульс»":     {{"Місяць студії", "monthly", 2200, 30, 25}},
	"Футбольна арена":           {{"Команда на місяць", "corporate", 3000, 30, 35}},
	"Тенісний клуб «Сет»":       {{"Місячний корт", "monthly", 2800, 30, 20}, {"Квартальний корт", "monthly", 7000, 90, 30}},
	"Плавання для початківців":  {{"Місячний", "monthly", 800, 30, 40}},
	"Плавання: професіонали":    {{"Місячний", "monthly", 1000, 30, 35}, {"Корпоративний", "corporate", 2500, 30, 50}},
	"Дитяче плавання":           {{"Місячний", "monthly", 700, 30, 30}},
	"Ранкова йога":              {{"Місячний", "monthly", 600, 30, 40}},
	"Вінʼяса-флоу":              {{"Місячний", "monthly", 750, 30, 35}},
	"Фітнес-мікс":               {{"Місячний", "monthly", 650, 30, 30}, {"Корпоративний", "corporate", 2000, 30, 45}},
	"Футбол для дітей":          {{"Місячний", "monthly", 500, 30, 30}},
	"Міні-футбол":               {{"Корпоративний", "corporate", 1800, 30, 40}},
	"Теніс для дорослих":        {{"Місячний", "monthly", 900, 30, 25}},
}

func addPlans(ctx context.Context, db *store.Store, hallID, sectionID *int64, name string) error {
	for _, d := range plans[name] {
		if _, err := db.CreatePlan(ctx, domain.MembershipPlan{
			HallID: hallID, SectionID: sectionID, Name: d.name, Kind: d.kind, Price: d.price, Days: d.days, DiscountPercent: d.pct,
		}); err != nil {
			return err
		}
	}
	return nil
}

func backfillPlans(ctx context.Context, db *store.Store) error {
	if existing, err := db.ListPlans(ctx, 0, 0); err != nil || len(existing) > 0 {
		return err
	}
	halls, err := db.ListHalls(ctx)
	if err != nil {
		return err
	}
	for _, h := range halls {
		if err := addPlans(ctx, db, &h.ID, nil, h.Name); err != nil {
			return err
		}
	}
	sections, err := db.ListSections(ctx, domain.SectionFilter{})
	if err != nil {
		return err
	}
	for _, s := range sections {
		if err := addPlans(ctx, db, nil, &s.ID, s.Name); err != nil {
			return err
		}
	}
	return nil
}

func round10(v float64) float64 { return math.Round(v/10) * 10 }

func addTiers(ctx context.Context, db *store.Store, hallID, sectionID *int64, base float64, defs []tierDef) error {
	for i, d := range defs {
		if _, err := db.CreateTier(ctx, domain.Tier{
			HallID: hallID, SectionID: sectionID, Name: d.name, Perks: d.perks, Price: round10(base * d.mult), Position: i,
		}); err != nil {
			return err
		}
	}
	return nil
}

// seed fills an empty database with demo data.
func seed(ctx context.Context, db *store.Store, auth *service.Auth) error {
	n, err := db.CountUsers(ctx)
	if err != nil {
		return err
	}
	if n > 0 { // database from an older version: only add the membership plans that did not exist yet
		return backfillPlans(ctx, db)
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

	type hallSeed struct {
		h     domain.Hall
		base  float64
		perks [4]string
	}
	hs := []hallSeed{
		{domain.Hall{Name: "Центральний спорткомплекс", Address: "вул. Городоцька, 100, Львів", Description: "Універсальний зал 40 місць і басейн 25 м. Оренда по годинах.", Capacity: 40, LoyaltyEnabled: true}, 600,
			[4]string{"Зал на годину", "+ інвентар (м'ячі, сітка, кеглі)", "+ суддя та табло", "+ роздягальня люкс, вода, відеозапис гри"}},
		{domain.Hall{Name: "Фітнес-студія «Пульс»", Address: "просп. Червоної Калини, 12, Львів", Description: "Світла студія для йоги, групових занять і майстер-класів.", Capacity: 20, LoyaltyEnabled: true}, 400,
			[4]string{"Студія на годину", "+ килимки та блоки", "+ звук і проєктор", "+ інструктор на всю годину"}},
		{domain.Hall{Name: "Футбольна арена", Address: "вул. Наукова, 7, Львів", Description: "Зал зі штучним покриттям для міні-футболу. Не бере участі в програмі лояльності.", Capacity: 14, LoyaltyEnabled: false}, 700,
			[4]string{"Поле на годину", "+ м'ячі та жилетки", "+ арбітр", "+ відеозйомка, напої, масажист"}},
		{domain.Hall{Name: "Тенісний клуб «Сет»", Address: "вул. Княгині Ольги, 25, Львів", Description: "Два закритих корти з покриттям хард. Програма лояльності не діє.", Capacity: 4, LoyaltyEnabled: false}, 500,
			[4]string{"Корт на годину", "+ ракетки та м'ячі", "+ тренер на 30 хвилин", "+ тренер на годину, роздягальня, напої"}},
	}
	halls := make([]domain.Hall, len(hs))
	for i, x := range hs {
		h, err := db.CreateHall(ctx, x.h)
		if err != nil {
			return err
		}
		halls[i] = h
		if err := addTiers(ctx, db, &h.ID, nil, x.base, tiers(x.perks)); err != nil {
			return err
		}
		if err := addPlans(ctx, db, &h.ID, nil, h.Name); err != nil {
			return err
		}
	}
	trainers := []domain.Trainer{
		{Name: "Андрій Мельник", Bio: "Майстер спорту з плавання, 12 років досвіду."},
		{Name: "Ірина Савчук", Bio: "Сертифікований інструктор з йоги та пілатесу."},
		{Name: "Максим Бойко", Bio: "Тренер з футболу, ліцензія UEFA B."},
		{Name: "Олег Данилюк", Bio: "Тенісний тренер, кандидат у майстри спорту."},
	}
	for i := range trainers {
		if trainers[i], err = db.CreateTrainer(ctx, trainers[i]); err != nil {
			return err
		}
	}

	type secSeed struct {
		s     domain.Section
		base  float64
		perks [4]string
	}
	ss := []secSeed{
		{domain.Section{Name: "Плавання для початківців", Sport: "swimming", Level: "beginner", AgeGroup: "adults", Description: "Постановка техніки, дихання, впевненість у воді.", HallID: halls[0].ID, TrainerID: &trainers[0].ID, LoyaltyEnabled: true}, 250,
			[4]string{"Місце в групі до 8 осіб", "+ рушник і шафка", "+ індивідуальна корекція техніки", "+ персональний тренер 60 хв"}},
		{domain.Section{Name: "Плавання: професіонали", Sport: "swimming", Level: "advanced", AgeGroup: "adults", Description: "Витривалість і швидкість.", HallID: halls[0].ID, TrainerID: &trainers[0].ID, LoyaltyEnabled: true}, 300,
			[4]string{"Своя доріжка в групі", "+ відеоаналіз гребка", "+ план тренувань на тиждень", "+ персональна доріжка і тренер"}},
		{domain.Section{Name: "Дитяче плавання", Sport: "swimming", Level: "beginner", AgeGroup: "kids", Description: "Заняття у малих групах, батьки можуть спостерігати.", HallID: halls[0].ID, TrainerID: &trainers[0].ID, LoyaltyEnabled: true}, 200,
			[4]string{"Група до 6 дітей", "+ рушник, шапочка, окуляри", "+ супровід у роздягальні", "+ індивідуальне заняття з тренером"}},
		{domain.Section{Name: "Ранкова йога", Sport: "yoga", Level: "beginner", AgeGroup: "adults", Description: "М'який старт дня: розтяжка і дихання.", HallID: halls[1].ID, TrainerID: &trainers[1].ID, LoyaltyEnabled: true}, 180,
			[4]string{"Практика з власним килимком", "+ килимок і блоки", "+ чай і аромотерапія", "+ приватна консультація інструктора"}},
		{domain.Section{Name: "Вінʼяса-флоу", Sport: "yoga", Level: "intermediate", AgeGroup: "adults", Description: "Динамічна практика.", HallID: halls[1].ID, TrainerID: &trainers[1].ID, LoyaltyEnabled: true}, 220,
			[4]string{"Місце в потоці", "+ килимок, ремені", "+ корекція асан", "+ міні-група до 3 осіб"}},
		{domain.Section{Name: "Фітнес-мікс", Sport: "fitness", Level: "intermediate", AgeGroup: "adults", Description: "Кардіо і силові у форматі колової тренування.", HallID: halls[1].ID, TrainerID: &trainers[1].ID, LoyaltyEnabled: true}, 200,
			[4]string{"Групове заняття", "+ рушник і вода", "+ план харчування", "+ персональний тренер 30 хв"}},
		{domain.Section{Name: "Футбол для дітей", Sport: "football", Level: "beginner", AgeGroup: "kids", Description: "Основи техніки та командна гра.", HallID: halls[2].ID, TrainerID: &trainers[2].ID, LoyaltyEnabled: false}, 150,
			[4]string{"Тренування в групі", "+ форма на заняття", "+ відеорозбір", "+ індивідуальна робота з тренером"}},
		{domain.Section{Name: "Міні-футбол", Sport: "football", Level: "intermediate", AgeGroup: "adults", Description: "Вечірні матчі 5x5.", HallID: halls[2].ID, TrainerID: &trainers[2].ID, LoyaltyEnabled: false}, 160,
			[4]string{"Місце в складі", "+ жилетки та вода", "+ суддя", "+ відео матчу та статистика"}},
		{domain.Section{Name: "Теніс для дорослих", Sport: "tennis", Level: "beginner", AgeGroup: "adults", Description: "Групові тренування на корті, до 4 осіб.", HallID: halls[3].ID, TrainerID: &trainers[3].ID, LoyaltyEnabled: false}, 280,
			[4]string{"Групове заняття", "+ ракетка на заняття", "+ розбір ударів", "+ пара з тренером"}},
	}
	sections := make([]domain.Section, len(ss))
	for i, x := range ss {
		sec, err := db.CreateSection(ctx, x.s)
		if err != nil {
			return err
		}
		sections[i] = sec
		if err := addTiers(ctx, db, nil, &sec.ID, x.base, tiers(x.perks)); err != nil {
			return err
		}
		if err := addPlans(ctx, db, nil, &sec.ID, sec.Name); err != nil {
			return err
		}
	}

	// Schedule for the next 30 days: sections meet twice a day except Sundays, halls are rented hourly 10:00-21:00.
	now := time.Now()
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	for d := 0; d < 30; d++ {
		date := day.AddDate(0, 0, d)
		add := func(x domain.Session) error {
			if !x.StartsAt.After(now) {
				return nil
			}
			_, err := db.CreateSession(ctx, x)
			return err
		}
		if date.Weekday() != time.Sunday {
			for i, s := range sections {
				for _, h := range []int{8 + (i%4)*2, 17 + i%3} {
					start := date.Add(time.Duration(h) * time.Hour)
					if err := add(domain.Session{
						Kind: domain.KindSection, SectionID: &s.ID, HallID: s.HallID, Title: s.Name,
						StartsAt: start, EndsAt: start.Add(time.Hour), Capacity: 8 + (i%3)*4, IsPool: s.Sport == "swimming",
					}); err != nil {
						return err
					}
				}
			}
		}
		for _, h := range halls {
			for hour := 10; hour <= 20; hour++ {
				start := date.Add(time.Duration(hour) * time.Hour)
				if err := add(domain.Session{
					Kind: domain.KindHall, HallID: h.ID, Title: "Оренда: " + h.Name,
					StartsAt: start, EndsAt: start.Add(time.Hour), Capacity: 1,
				}); err != nil {
					return err
				}
			}
		}
	}
	_, err = db.CreatePromotion(ctx, domain.Promotion{Title: "Зимовий старт", Percent: 10, Active: true})
	return err
}
