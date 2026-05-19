package auction_entity

import (
	"context"
	"fullcycle-auction_go/internal/internal_error"
)

// AuctionRepository implements AuctionRepositoryInterface
type AuctionRepository struct {
	// In-memory storage for demonstration purposes
	auctions map[string]*Auction
}

// NewAuctionRepository creates a new instance of AuctionRepository
func NewAuctionRepository() *AuctionRepository {
	return &AuctionRepository{
		auctions: make(map[string]*Auction),
	}
}

// CloseAuction updates the status of an auction to Completed
func (ar *AuctionRepository) CloseAuction(ctx context.Context, id string) *internal_error.InternalError {
	auction, exists := ar.auctions[id]
	if !exists {
		return internal_error.NewNotFoundError("auction not found")
	}

	auction.Status = Completed
	return nil
}

// CreateAuction implements AuctionRepositoryInterface
func (ar *AuctionRepository) CreateAuction(
	ctx context.Context,
	auctionEntity *Auction) *internal_error.InternalError {
	ar.auctions[auctionEntity.Id] = auctionEntity
	return nil
}

// FindAuctions implements AuctionRepositoryInterface
func (ar *AuctionRepository) FindAuctions(
	ctx context.Context,
	status AuctionStatus,
	category, productName string) ([]Auction, *internal_error.InternalError) {
	var results []Auction
	for _, auction := range ar.auctions {
		if auction.Status == status {
			results = append(results, *auction)
		}
	}
	return results, nil
}

// FindAuctionById implements AuctionRepositoryInterface
func (ar *AuctionRepository) FindAuctionById(
	ctx context.Context, id string) (*Auction, *internal_error.InternalError) {
	auction, exists := ar.auctions[id]
	if !exists {
		return nil, internal_error.NewNotFoundError("auction not found")
	}
	return auction, nil
}
