package grpc

import (
	"context"
	"messaging-app/services/messaging/backend/repository"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func DbInterceptor(contextDb repository.ContextDb) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {

		// Inject DB handle into context
		dbCtx, err := contextDb.WithContext(ctx)
		if err != nil {
			return nil, status.Errorf(codes.Internal, "failed to inject DB: %v", err)
		}

		// Call the actual handler
		resp, err := handler(dbCtx, req)

		// Commit or rollback
		if err != nil {
			if !contextDb.IsCommittedOrRolledBack(dbCtx) {
				_ = contextDb.Rollback(dbCtx)
			}
			return nil, err
		}

		if !contextDb.IsCommittedOrRolledBack(dbCtx) {
			_ = contextDb.Commit(dbCtx)
		}

		return resp, nil
	}
}
