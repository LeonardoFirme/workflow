// internal/engine/machine.go
package engine

import (
	"errors"

	"github.com/LeonardoFirme/workflow/pkg/models"
)

var ErrInvalidTransition = errors.New("transição de estado não permitida pelo motor de regras")

type StateMachine struct {
	Rules map[models.Status][]models.Status
}

func NewStateMachine() *StateMachine {
	return &StateMachine{
		Rules: map[models.Status][]models.Status{
			models.StatusDraft:   {models.StatusPending},
			models.StatusPending: {models.StatusActive, models.StatusDraft},
			models.StatusActive:  {models.StatusCompleted, models.StatusArchived},
		},
	}
}

func (sm *StateMachine) Validate(current models.Status, next models.Status) error {
	allowed, ok := sm.Rules[current]
	if !ok {
		return ErrInvalidTransition
	}

	for _, status := range allowed {
		if status == next {
			return nil
		}
	}
	return ErrInvalidTransition
}