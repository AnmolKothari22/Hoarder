package repository
import(
	"context"
	"github.com/AnmolKothari22/Hoarder/internal/models"
    "github.com/google/uuid"
)

type FileRepository interface {
    Create(ctx context.Context, file *models.File) error

    GetByID(ctx context.Context, id uuid.UUID) (*models.File, error)

    GetFilenamesByUserID(ctx context.Context, userID uuid.UUID) ([]models.File, error)

    Delete(ctx context.Context, id uuid.UUID) error
}