package repository

import (
	"errors"
	"testing"

	"ai-usage-tracker/api/internal/domain"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

func TestTokenRoundTrip(t *testing.T) {
	sortKey := "TS#2026-12-15T10:30:00.000000000Z#abc"
	token := tokenFrom(map[string]types.AttributeValue{
		"SK": &types.AttributeValueMemberS{Value: sortKey},
	})

	got, err := decodeToken(token)
	if err != nil || got != sortKey {
		t.Fatalf("esperava %q, recebeu %q (%v)", sortKey, got, err)
	}
}

func TestDecodeTokenRejectsInvalid(t *testing.T) {
	// "RVZFTlQjMQ" é base64 válido de "EVENT#1", que não é uma sort key de evento.
	for _, token := range []string{"%%%", "abc", "RVZFTlQjMQ"} {
		if _, err := decodeToken(token); !errors.Is(err, domain.ErrInvalidToken) {
			t.Errorf("%q deveria ser inválido, recebeu %v", token, err)
		}
	}
}

func TestIsDuplicate(t *testing.T) {
	canceled := func(code string) error {
		return &types.TransactionCanceledException{
			CancellationReasons: []types.CancellationReason{{Code: aws.String(code)}},
		}
	}

	if !isDuplicate(canceled("ConditionalCheckFailed")) {
		t.Error("trava existente deveria ser duplicado")
	}
	if !isConflict(canceled("TransactionConflict")) || isConflict(canceled("ConditionalCheckFailed")) {
		t.Error("só TransactionConflict é conflito")
	}
	if isDuplicate(canceled("ThrottlingError")) {
		t.Error("outro cancelamento não é duplicado")
	}
	if isDuplicate(errors.New("falha de rede")) || isDuplicate(nil) {
		t.Error("erro comum não é duplicado")
	}
}
