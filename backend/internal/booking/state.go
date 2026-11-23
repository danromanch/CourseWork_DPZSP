// Package booking contains the booking lifecycle (State) and the use-case Facade.
package booking

import "sportbook/internal/domain"

// State is the GoF State: each state decides which transitions are legal.
type State interface {
	Status() domain.BookingStatus
	Confirm() (State, error)
	Cancel() (State, error)
	Complete() (State, error)
}

func StateOf(s domain.BookingStatus) State {
	switch s {
	case domain.StatusConfirmed:
		return confirmed{}
	case domain.StatusCancelled:
		return cancelled{}
	case domain.StatusCompleted:
		return completed{}
	default:
		return pending{}
	}
}

type base struct{}

func (base) Confirm() (State, error)  { return nil, domain.ErrInvalidState }
func (base) Cancel() (State, error)   { return nil, domain.ErrInvalidState }
func (base) Complete() (State, error) { return nil, domain.ErrInvalidState }

type pending struct{ base }

func (pending) Status() domain.BookingStatus { return domain.StatusPending }
func (pending) Confirm() (State, error)      { return confirmed{}, nil }
func (pending) Cancel() (State, error)       { return cancelled{}, nil }

type confirmed struct{ base }

func (confirmed) Status() domain.BookingStatus { return domain.StatusConfirmed }
func (confirmed) Cancel() (State, error)       { return cancelled{}, nil }
func (confirmed) Complete() (State, error)     { return completed{}, nil }

type cancelled struct{ base }

func (cancelled) Status() domain.BookingStatus { return domain.StatusCancelled }

type completed struct{ base }

func (completed) Status() domain.BookingStatus { return domain.StatusCompleted }
