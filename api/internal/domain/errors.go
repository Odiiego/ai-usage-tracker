package domain

import "errors"

// ErrDuplicateEvent indica que o event_id já foi registrado.
var ErrDuplicateEvent = errors.New("evento já registrado")
