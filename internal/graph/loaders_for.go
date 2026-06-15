package graph

import (
	"context"
	dataloaders "todo-sap-onboarding/internal/graph/dataloader"
	"todo-sap-onboarding/internal/middleware"
)

func loadersFor(ctx context.Context) *dataloaders.Loaders {
	return ctx.Value(middleware.LoadersKey).(*dataloaders.Loaders)
}
