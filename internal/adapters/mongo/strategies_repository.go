package mongo

import (
	"context"
	"errors"
	"fmt"

	"github.com/leon-devs/trader-backend_monorepo/internal/domain"
	"github.com/leon-devs/trader-backend_monorepo/internal/ports"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type strategiesRepo struct {
	strategiesColl *mongo.Collection
}

func NewStrategiesRepository(strategiesColl *mongo.Collection) ports.StrategiesRepository {
	repo := &strategiesRepo{
		strategiesColl: strategiesColl,
	}

	return repo
}

func (repo *strategiesRepo) Insert(ctx context.Context, strategy *domain.Strategy) (string, error) {
	strategyDTO, err := fromStrategyCoreToDTO(strategy)
	if err != nil {
		return "", fmt.Errorf("errr")
	}

	result, err := repo.strategiesColl.InsertOne(ctx, strategyDTO)
	if err != nil {
		return "", fmt.Errorf("errr")
	}

	strategyID, ok := result.InsertedID.(bson.ObjectID)
	if !ok {
		return "", fmt.Errorf("errr")
	}

	return strategyID.Hex(), nil
}

func (repo *strategiesRepo) GetByID(ctx context.Context, id string) (*domain.Strategy, error) {
	mongoID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, fmt.Errorf("errr")
	}

	filter := bson.M{
		"_id": mongoID,
	}

	result := repo.strategiesColl.FindOne(ctx, filter)
	if result.Err() != nil {
		if errors.Is(result.Err(), mongo.ErrNoDocuments) {
			return nil, fmt.Errorf("errr")
		}

		return nil, fmt.Errorf("errr")
	}

	var strategyDTO StrategyDTO
	if err = result.Decode(&strategyDTO); err != nil {
		return nil, fmt.Errorf("errr")
	}

	strategy := fromStrategyDTOToCore(strategyDTO)

	return &strategy, nil
}
