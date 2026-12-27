package repository

import (
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

func TestIsDuplicate(t *testing.T) {
	canceled := func(code string) error {
		return &types.TransactionCanceledException{
			CancellationReasons: []types.CancellationReason{{Code: aws.String(code)}},
		}
	}

	if !isDuplicate(canceled("ConditionalCheckFailed")) {
		t.Error("trava existente deveria ser duplicado")
	}
	if isDuplicate(canceled("ThrottlingError")) {
		t.Error("outro cancelamento não é duplicado")
	}
	if isDuplicate(errors.New("falha de rede")) || isDuplicate(nil) {
		t.Error("erro comum não é duplicado")
	}
}
