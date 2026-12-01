package repository
import(
	"context"
	"github.com/AnmolKothari22/Hoarder/internal/models"
)

type FileRepository interface {
    Create(ctx context.Context, file *models.File) error

    GetByID(ctx context.Context, id string) (*models.File, error)

    GetByUserID(ctx context.Context, userID string) ([]models.File, error)

    Delete(ctx context.Context, id string) error
}