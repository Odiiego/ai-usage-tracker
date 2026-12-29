//go:build integration

// Testes contra o DynamoDB do LocalStack. Rode com: make test-integration
package repository

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"ai-usage-tracker/api/internal/domain"
)

// newTestRepo cria uma tabela só para o teste e a apaga no final.
func newTestRepo(t *testing.T) *Dynamo {
	t.Helper()
	t.Setenv("AWS_ACCESS_KEY_ID", "test")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "test")
	t.Setenv("AWS_REGION", "us-east-1")
	endpoint := os.Getenv("DYNAMODB_ENDPOINT")
	if endpoint == "" {
		endpoint = "http://localhost:4566"
	}

	ctx := context.Background()
	cfg, err := awsconfig.LoadDefaultConfig(ctx)
	if err != nil {
		t.Fatal(err)
	}
	client := dynamodb.NewFromConfig(cfg, func(o *dynamodb.Options) {
		o.BaseEndpoint = aws.String(endpoint)
	})

	table := aws.String(fmt.Sprintf("test_%d", time.Now().UnixNano()))
	_, err = client.CreateTable(ctx, &dynamodb.CreateTableInput{
		TableName:   table,
		BillingMode: types.BillingModePayPerRequest,
		AttributeDefinitions: []types.AttributeDefinition{
			{AttributeName: aws.String("PK"), AttributeType: types.ScalarAttributeTypeS},
			{AttributeName: aws.String("SK"), AttributeType: types.ScalarAttributeTypeS},
		},
		KeySchema: []types.KeySchemaElement{
			{AttributeName: aws.String("PK"), KeyType: types.KeyTypeHash},
			{AttributeName: aws.String("SK"), KeyType: types.KeyTypeRange},
		},
	})
	if err != nil {
		t.Fatalf("criar tabela (o LocalStack está no ar?): %v", err)
	}
	t.Cleanup(func() {
		_, _ = client.DeleteTable(ctx, &dynamodb.DeleteTableInput{TableName: table})
	})

	waiter := dynamodb.NewTableExistsWaiter(client)
	if err := waiter.Wait(ctx, &dynamodb.DescribeTableInput{TableName: table}, 30*time.Second); err != nil {
		t.Fatal(err)
	}
	return NewDynamo(client, *table)
}

func save(t *testing.T, repo *Dynamo, id, developerID, timestamp string) {
	t.Helper()
	ts, err := time.Parse(time.RFC3339Nano, timestamp)
	if err != nil {
		t.Fatal(err)
	}
	err = repo.Save(context.Background(), domain.Event{
		ID: id, DeveloperID: developerID, Tool: "devin",
		Quantity: 1, CostMicros: 1_000_000, Timestamp: ts,
	})
	if err != nil {
		t.Fatalf("gravar %s: %v", id, err)
	}
}

func ids(events []domain.Event) []string {
	out := []string{}
	for _, event := range events {
		out = append(out, event.ID)
	}
	return out
}

func TestListByDeveloperNewestFirst(t *testing.T) {
	repo := newTestRepo(t)
	// Gravados fora de ordem de propósito.
	save(t, repo, "meio", "dev-1", "2026-12-10T10:00:00Z")
	save(t, repo, "novo", "dev-1", "2026-12-10T10:00:00.5Z")
	save(t, repo, "antigo", "dev-1", "2026-11-01T10:00:00Z")
	save(t, repo, "de-outro", "dev-2", "2026-12-20T10:00:00Z")

	events, _, err := repo.ListByDeveloper(context.Background(), "dev-1", 2, "")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := ids(events), []string{"novo", "meio"}; !slices.Equal(got, want) {
		t.Errorf("esperava %v, recebeu %v", want, got)
	}
}

func TestSaveConcurrentDuplicates(t *testing.T) {
	repo := newTestRepo(t)
	event := domain.Event{
		ID: "simultaneo", DeveloperID: "dev-1", Tool: "devin",
		Quantity: 1, Timestamp: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC),
	}

	const attempts = 10
	results := make(chan error, attempts)
	for range attempts {
		go func() { results <- repo.Save(context.Background(), event) }()
	}

	saved := 0
	for range attempts {
		switch err := <-results; {
		case err == nil:
			saved++
		case !errors.Is(err, domain.ErrDuplicateEvent):
			t.Errorf("esperava duplicado, recebeu %v", err)
		}
	}
	if saved != 1 {
		t.Errorf("exatamente um envio deveria gravar, gravaram %d", saved)
	}
}

func TestListByDeveloperPagination(t *testing.T) {
	repo := newTestRepo(t)
	for day := 1; day <= 4; day++ {
		save(t, repo, fmt.Sprintf("dia-%d", day), "dev-1", fmt.Sprintf("2026-12-0%dT10:00:00Z", day))
	}

	first, next, err := repo.ListByDeveloper(context.Background(), "dev-1", 2, "")
	if err != nil || next == "" {
		t.Fatalf("primeira página deveria ter token: %v", err)
	}
	second, next, err := repo.ListByDeveloper(context.Background(), "dev-1", 2, next)
	if err != nil {
		t.Fatal(err)
	}

	got := append(ids(first), ids(second)...)
	if want := []string{"dia-4", "dia-3", "dia-2", "dia-1"}; !slices.Equal(got, want) {
		t.Errorf("esperava %v, recebeu %v", want, got)
	}
	// A última página veio cheia, mas não há mais nada depois dela.
	if next != "" {
		t.Errorf("não deveria haver próxima página, recebeu %q", next)
	}
}

func TestListByPeriodBoundaries(t *testing.T) {
	repo := newTestRepo(t)
	save(t, repo, "fim-nov", "dev-1", "2026-11-30T23:59:59.999Z")
	save(t, repo, "inicio-dez", "dev-1", "2026-12-01T00:00:00Z")
	save(t, repo, "fim-dez", "dev-1", "2026-12-31T23:59:59Z")
	// Já é janeiro em UTC, mesmo sendo dezembro no fuso enviado.
	save(t, repo, "virada", "dev-1", "2026-12-31T22:00:00-03:00")

	tests := []struct {
		period string
		want   []string
	}{
		{"2026-12", []string{"fim-dez", "inicio-dez"}},
		{"2027-01", []string{"virada"}},
		{"2027", []string{"virada"}},
	}
	for _, tt := range tests {
		events, err := repo.ListByPeriod(context.Background(), "dev-1", tt.period)
		if err != nil {
			t.Fatal(err)
		}
		got := ids(events)
		slices.Sort(got)
		if !slices.Equal(got, tt.want) {
			t.Errorf("%s: esperava %v, recebeu %v", tt.period, tt.want, got)
		}
	}
}

func TestSaveRejectsDuplicate(t *testing.T) {
	repo := newTestRepo(t)
	save(t, repo, "repetido", "dev-1", "2026-12-01T10:00:00Z")

	err := repo.Save(context.Background(), domain.Event{
		ID: "repetido", DeveloperID: "dev-2", Tool: "devin",
		Quantity: 1, Timestamp: time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC),
	})
	if !errors.Is(err, domain.ErrDuplicateEvent) {
		t.Fatalf("esperava ErrDuplicateEvent, recebeu %v", err)
	}

	events, _, err := repo.ListByDeveloper(context.Background(), "dev-2", 10, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 0 {
		t.Errorf("o duplicado não deveria ter sido gravado: %v", ids(events))
	}
}
