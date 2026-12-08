//go:build e2e

package e2e_test

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"

	pb "github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/pkg/pb/orchestrator"
)

const (
	tasksStream      = "E2E_TASKS"
	resultsStream    = "E2E_RESULTS"
	resultsConsumer  = "orchestrator-e2e"
	operationTimeout = 5 * time.Second
)

func TestMain(m *testing.M) {
	if err := awaitApplication(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	os.Exit(m.Run())
}

func awaitApplication() error {
	address := os.Getenv("ORCHESTRATOR_E2E_GRPC_ADDRESS")
	if address == "" {
		return fmt.Errorf("ORCHESTRATOR_E2E_GRPC_ADDRESS is required")
	}

	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return err
	}
	defer conn.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client := pb.NewOrchestratorClient(conn)
	_, err = client.GetSearch(
		userContext(ctx, uuid.NewString()),
		&pb.GetSearchRequest{SearchId: uuid.NewString()},
		grpc.WaitForReady(true),
	)
	if status.Code(err) != codes.NotFound {
		return fmt.Errorf("wait for orchestrator: expected NotFound for a fresh search ID, got %v", err)
	}

	return nil
}
