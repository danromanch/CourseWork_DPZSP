// Package domain holds the entities and rules shared by every layer.
package domain

import (
	"errors"
	"time"
)

type Role string

const (
	RoleClient Role = "client"
	RoleAdmin  Role = "admin"
)

type User struct {
	ID           int64     `db:"id" json:"id"`
	Email        string    `db:"email" json:"email"`
	PasswordHash string    `db:"password_hash" json:"-"`
	Name         string    `db:"name" json:"name"`
	Phone        string    `db:"phone" json:"phone"`
	PhotoURL     string    `db:"photo_url" json:"photoUrl"`
	Preferences  string    `db:"preferences" json:"preferences"`
	Role         Role      `db:"role" json:"role"`
	CreatedAt    time.Time `db:"created_at" json:"createdAt"`
}

type Hall struct {
	ID          int64  `db:"id" json:"id"`
	Name        string `db:"name" json:"name"`
	Address     string `db:"address" json:"address"`
	Description string `db:"description" json:"description"`
	Capacity    int    `db:"capacity" json:"capacity"`
}

type Trainer struct {
	ID   int64  `db:"id" json:"id"`
	Name string `db:"name" json:"name"`
	Bio  string `db:"bio" json:"bio"`
}

type Section struct {
	ID          int64   `db:"id" json:"id"`
	Name        string  `db:"name" json:"name"`
	Sport       string  `db:"sport" json:"sport"`
	Level       string  `db:"level" json:"level"`
	AgeGroup    string  `db:"age_group" json:"ageGroup"`
	Description string  `db:"description" json:"description"`
	HallID      int64   `db:"hall_id" json:"hallId"`
	TrainerID   *int64  `db:"trainer_id" json:"trainerId"`
	Price       float64 `db:"price" json:"price"`
	HallName    string  `db:"hall_name" json:"hallName"`
	TrainerName *string `db:"trainer_name" json:"trainerName"`
}

type SectionFilter struct {
	Sport, Level, AgeGroup string
}

type SessionKind string

const (
	KindSection SessionKind = "section"
	KindHall    SessionKind = "hall"
)

// Session is a bookable time slot: either a seat in a section or a whole hall.
type Session struct {
	ID        int64       `db:"id" json:"id"`
	Kind      SessionKind `db:"kind" json:"kind"`
	SectionID *int64      `db:"section_id" json:"sectionId"`
	HallID    int64       `db:"hall_id" json:"hallId"`
	Title     string      `db:"title" json:"title"`
	StartsAt  time.Time   `db:"starts_at" json:"startsAt"`
	EndsAt    time.Time   `db:"ends_at" json:"endsAt"`
	Capacity  int         `db:"capacity" json:"capacity"`
	Price     float64     `db:"price" json:"price"`
	IsPool    bool        `db:"is_pool" json:"isPool"`
	Taken     int         `db:"taken" json:"taken"`
	HallName  string      `db:"hall_name" json:"hallName"`
}

func (s Session) Free() int { return s.Capacity - s.Taken }

type BookingStatus string

const (
	StatusPending   BookingStatus = "pending"
	StatusConfirmed BookingStatus = "confirmed"
	StatusCancelled BookingStatus = "cancelled"
	StatusCompleted BookingStatus = "completed"
)

type Booking struct {
	ID             int64         `db:"id" json:"id"`
	UserID         int64         `db:"user_id" json:"userId"`
	SessionID      int64         `db:"session_id" json:"sessionId"`
	Status         BookingStatus `db:"status" json:"status"`
	Price          float64       `db:"price" json:"price"`
	PointsEarned   int           `db:"points_earned" json:"pointsEarned"`
	PaymentRef     string        `db:"payment_ref" json:"paymentRef"`
	CreatedAt      time.Time     `db:"created_at" json:"createdAt"`
	SessionTitle   string        `db:"session_title" json:"sessionTitle"`
	StartsAt       time.Time     `db:"starts_at" json:"startsAt"`
	HallName       string        `db:"hall_name" json:"hallName"`
	UserEmail      string        `db:"user_email" json:"userEmail,omitempty"`
	PriceBreakdown string        `db:"-" json:"priceBreakdown,omitempty"`
}

type MembershipType string

const (
	MembershipMonthly   MembershipType = "monthly"
	MembershipCorporate MembershipType = "corporate"
)

type Membership struct {
	ID         int64          `db:"id" json:"id"`
	UserID     int64          `db:"user_id" json:"userId"`
	Type       MembershipType `db:"type" json:"type"`
	ValidUntil time.Time      `db:"valid_until" json:"validUntil"`
	Price      float64        `db:"price" json:"price"`
}

func (m Membership) Active(now time.Time) bool { return m.ValidUntil.After(now) }

type CardTier string

const (
	TierStandard  CardTier = "standard"
	TierPremium   CardTier = "premium"
	TierCorporate CardTier = "corporate"
)

type LoyaltyCard struct {
	UserID int64    `db:"user_id" json:"userId"`
	Tier   CardTier `db:"tier" json:"tier"`
	Points int      `db:"points" json:"points"`
}

type Promotion struct {
	ID      int64     `db:"id" json:"id"`
	Title   string    `db:"title" json:"title"`
	Percent float64   `db:"percent" json:"percent"`
	Active  bool      `db:"active" json:"active"`
	Created time.Time `db:"created_at" json:"createdAt"`
}

type Notification struct {
	ID        int64     `db:"id" json:"id"`
	UserID    int64     `db:"user_id" json:"userId"`
	Title     string    `db:"title" json:"title"`
	Body      string    `db:"body" json:"body"`
	Read      bool      `db:"read" json:"read"`
	CreatedAt time.Time `db:"created_at" json:"createdAt"`
}

type Stats struct {
	Users       int          `json:"users"`
	Bookings    int          `json:"bookings"`
	Revenue     float64      `json:"revenue"`
	TopSections []NamedCount `json:"topSections"`
}

type NamedCount struct {
	Name  string `db:"name" json:"name"`
	Count int    `db:"count" json:"count"`
}

var (
	ErrNotFound     = errors.New("not found")
	ErrSessionFull  = errors.New("session is full")
	ErrForbidden    = errors.New("forbidden")
	ErrInvalidState = errors.New("transition is not allowed in the current state")
	ErrConflict     = errors.New("already exists")
	ErrBadInput     = errors.New("bad input")
	ErrPayment      = errors.New("payment failed")
	ErrUnauthorized = errors.New("invalid credentials")
)
