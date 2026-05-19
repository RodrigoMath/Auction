package auction_usecase

import (
	"context"
	"fullcycle-auction_go/internal/entity/auction_entity"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestCloseAuction(t *testing.T) {
	// Setup
	repository := auction_entity.NewAuctionRepository()
	useCase := NewAuctionUseCase(repository, nil)

	// Create test auction
	input := AuctionInputDTO{
		ProductName: "Test Product",
		Category:    "TestCategory",
		Description: "This is a test auction",
		Condition:   1,
	}

	// Execute
	err := useCase.CreateAuction(context.Background(), input)
	assert.Nil(t, err, "Failed to create auction")

	// Get created auction
	auctions, err := repository.FindAuctions(context.Background(), auction_entity.Active, "", "")
	assert.Nil(t, err, "Failed to find auction")
	assert.NotEmpty(t, auctions, "Auction list should not be empty")
	auction := auctions[0]

	// Close auction
	err = repository.CloseAuction(context.Background(), auction.Id)
	assert.Nil(t, err, "Failed to close auction")

	// Verify result
	updatedAuction, err := repository.FindAuctionById(context.Background(), auction.Id)
	assert.Nil(t, err, "Failed to find updated auction")
	assert.Equal(t, auction_entity.Completed, updatedAuction.Status, "Auction status should be Completed")
}

func TestCloseAuctionNotFound(t *testing.T) {
	// Setup
	repository := auction_entity.NewAuctionRepository()

	// Execute
	err := repository.CloseAuction(context.Background(), "non-existent-id")

	// Verify
	assert.NotNil(t, err, "Expected error for non-existent auction, but got nil")
	assert.Equal(t, "auction not found", err.Error(), "Expected error message to match")
}

func TestAuctionAutomaticClosure(t *testing.T) {
	// Setup
	os.Setenv("AUCTION_CLOSE_TIME", "10ms")
	defer os.Unsetenv("AUCTION_CLOSE_TIME")

	repository := auction_entity.NewAuctionRepository()
	useCase := NewAuctionUseCase(repository, nil)

	input := AuctionInputDTO{
		ProductName: "Auto Close Product",
		Category:    "TestCategory",
		Description: "This auction should close automatically",
		Condition:   1,
	}

	// Execute
	err := useCase.CreateAuction(context.Background(), input)
	if err != nil {
		t.Fatalf("Failed to create auction: %v", err)
	}

	auctions, err := repository.FindAuctions(context.Background(), auction_entity.Active, "", "")
	assert.Nil(t, err, "Failed to find active auction")
	assert.NotEmpty(t, auctions, "Auction list should not be empty")
	auctionID := auctions[0].Id

	time.Sleep(30 * time.Millisecond)

	updatedAuction, err := repository.FindAuctionById(context.Background(), auctionID)
	assert.Nil(t, err, "Failed to find updated auction")
	assert.Equal(t, auction_entity.Completed, updatedAuction.Status, "Auction status should be Completed")
}
