package domain

import "errors"

// ErrDuplicateEvent indica que o event_id já foi registrado.
var ErrDuplicateEvent = errors.New("evento já registrado")

// ErrInvalidToken indica um next_token que não foi emitido pela API.
var ErrInvalidToken = errors.New("token de paginação inválido")
